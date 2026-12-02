package internal

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	pkgerrors "github.com/pkg/errors"
	"github.com/yendo-eng/remuda/internal/agentlauncher"
	"github.com/yendo-eng/remuda/internal/docker"
	"github.com/yendo-eng/remuda/internal/env"
	"github.com/yendo-eng/remuda/internal/session"
	"github.com/yendo-eng/remuda/internal/util"
	"github.com/yendo-eng/remuda/internal/util/shell"
)

type agentLaunchCommand struct {
	Workspace string

	SessionName string

	// Agent is the session's agent and the source of its container env and
	// mounts; Command and Args may come from a custom command instead.
	Agent agentlauncher.AgentLauncher
	// AgentEnvironment is set only when Command comes from Agent.
	AgentEnvironment map[string]string
	Model            string
	Command          string
	Args             []string
	Prompt           string

	Detached bool
	Attach   bool

	ReplaceExisting bool

	Container           bool
	ContainerImage      string
	ContainerOpts       []string
	ContainerInheritEnv []string

	EnvOverrides map[string]string
}

type agentLaunchResult struct {
	Workspace      string
	ContainerName  string
	ContainerImage string
}

func (k Remuda) launchAgentSession(cmd agentLaunchCommand) (agentLaunchResult, error) {
	workspace := strings.TrimSpace(cmd.Workspace)
	if workspace == "" {
		return agentLaunchResult{}, pkgerrors.New("workspace path is empty")
	}

	workspaceAbs, err := filepath.Abs(workspace)
	if err != nil {
		workspaceAbs = workspace
	}

	sessionName := strings.TrimSpace(cmd.SessionName)
	if sessionName == "" {
		sessionName = session.SessionNameFromWorkspaceName(workspaceAbs)
	}

	containerName := docker.ContainerNameFromSession(sessionName)

	envProvider := k.launchEnvProvider(cmd, sessionName)
	launch, err := k.composeLaunchCommand(cmd, workspaceAbs, sessionName, containerName, envProvider)
	if err != nil {
		return agentLaunchResult{}, err
	}
	launchCmd := launch.shell
	containerImage := launch.image

	result := agentLaunchResult{
		Workspace:      workspaceAbs,
		ContainerName:  containerName,
		ContainerImage: containerImage,
	}

	if !cmd.Detached {
		execCmd := util.CmdWithEnv(k.Logger, launchEnvValues(envProvider), "bash", "-lc", launchCmd)
		execCmd.Dir = workspaceAbs
		execCmd.Stdin = k.IO.In
		execCmd.Stdout = k.IO.Out
		execCmd.Stderr = k.IO.Err
		return result, execCmd.Run()
	}

	// When --force is supplied, also delete any existing session with the same
	// name so the relaunched workspace starts cleanly.
	if cmd.ReplaceExisting {
		if _, err := k.Multiplexer.Find(sessionName); err == nil {
			logger := k.Logger
			logger.Debug().Str("session", sessionName).Msg("existing session found; killing due to --force")
			if err := k.Multiplexer.Kill(sessionName); err != nil {
				return agentLaunchResult{}, pkgerrors.Wrapf(err, "killing existing session %q", sessionName)
			}
		} else if !errors.Is(err, session.ErrSessionNotFound) {
			return agentLaunchResult{}, pkgerrors.Wrapf(err, "checking for existing session %q", sessionName)
		}
	}

	// Keep detached command text limited to navigation + launch. Agent metadata
	// and secrets travel through the session start environment so values such as
	// OPENAI_API_KEY never appear in shell history, multiplexer buffers, or logs.
	startCmd := fmt.Sprintf("cd %s && %s", shell.SingleQuote(workspaceAbs), launchCmd)
	startCmd = wrapWithCrashRecoverySleep(startCmd)
	agentEnv := cmd.AgentEnvironment
	launchEnvNames := make([]string, 0, len(cmd.EnvOverrides)+len(agentEnv))
	for key := range cmd.EnvOverrides {
		launchEnvNames = append(launchEnvNames, key)
	}
	for key := range agentEnv {
		launchEnvNames = append(launchEnvNames, key)
	}
	extraEnvNames := cmd.ContainerInheritEnv
	if cmd.Container {
		extraEnvNames = slices.Concat(extraEnvNames, slices.Collect(maps.Keys(cmd.Agent.ContainerEnv())))
	}
	if err := k.Multiplexer.Start(session.AgentStart{
		SessionName: sessionName,
		Workspace:   workspaceAbs,
		Command:     startCmd,
		CommandArgv: launch.argv,
		Container:   cmd.Container,
		Agent:       cmd.Agent.Name(),
		Args:        cmd.Args,
		Prompt:      cmd.Prompt,
		Env:         launchEnvValues(envProvider),
		ForwardEnv:  isolatedSessionEnvNames(extraEnvNames, launchEnvNames),
	}); err != nil {
		return agentLaunchResult{}, pkgerrors.Wrapf(err, "starting %s session %s", k.Multiplexer.Name(), sessionName)
	}

	if cmd.Attach {
		return result, k.SessionAttach(sessionName)
	}

	return result, nil
}

func validateMultiplexerLaunch(manager session.Multiplexer, agentCmd string) error {
	if manager.Name() != string(session.MultiplexerHerdrTUI) {
		return nil
	}
	if strings.TrimSpace(agentCmd) != "" {
		return session.UnsupportedAgentCommandError{}
	}
	return nil
}

// sessionAgentArgs returns the extra arguments agent needs in manager's
// sessions, which are started only for detached launches.
func sessionAgentArgs(manager session.Multiplexer, detached bool, agent string) []string {
	// Without --no-daemon, Codex's commands run outside hc.
	if detached && manager.Name() == string(session.MultiplexerHerdrCore) && agent == "codex" {
		return []string{"--no-daemon"}
	}
	return nil
}

func (k Remuda) launchEnvProvider(cmd agentLaunchCommand, sessionName string) env.Provider {
	// The launch boundary owns env overrides for both inline and detached
	// starts. Do not convert these to command-string prefixes; detached
	// and container runs depend on the process/session environment carrying
	// the actual values.
	provider := env.NewMutableProvider(k.envProvider())
	for key, value := range cmd.EnvOverrides {
		if strings.TrimSpace(key) == "" {
			continue
		}
		provider.Setenv(key, value)
	}
	for key, value := range cmd.AgentEnvironment {
		provider.Setenv(key, value)
	}

	provider.Setenv("REMUDA_AGENT", cmd.Agent.Name())
	if strings.TrimSpace(cmd.Model) != "" {
		provider.Setenv("REMUDA_MODEL", cmd.Model)
	}
	// Set BD_ACTOR to the session name so beads issue tracking can attribute
	// actions to the running Remuda agent/session.
	provider.Setenv("BD_ACTOR", sessionName)
	if cmd.Container {
		for name, value := range cmd.Agent.ContainerEnv() {
			if value != "" {
				provider.Setenv(name, value)
			}
		}
	}

	return provider
}

func launchEnvValues(provider env.Provider) []string {
	envValues := env.Environ(provider)
	if !envHasKey(envValues, "PATH") {
		if path := strings.TrimSpace(os.Getenv("PATH")); path != "" {
			envValues = append(envValues, "PATH="+path)
		}
	}
	return envValues
}
