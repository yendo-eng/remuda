package agentlauncher

import (
	"slices"

	"github.com/rs/zerolog"
	"github.com/yendo-eng/remuda/internal/env"
)

// bashLauncher starts an interactive bash shell as the "agent".
// The prompt is ignored; this is useful for manual sessions/testing.
type bashLauncher struct{}

func Bash() AgentLauncher { return bashLauncher{} }

func (b bashLauncher) Name() string { return "bash" }

func (b bashLauncher) Arguments(_ string, extraArgs ...string) []string {
	return b.launch(extraArgs...).argv()
}

func (bashLauncher) Environment() map[string]string { return nil }

func (b bashLauncher) Command(prompt string, extraArgs ...string) string {
	return b.launch(extraArgs...).command()
}

func (b bashLauncher) launch(extraArgs ...string) launch {
	command := launch{executable: "bash"}
	command.raw("-l")
	command.quoted(extraArgs...)
	return command
}

func (b bashLauncher) WithCloud(string, string) (AgentLauncher, bool) {
	return b, false
}

func (b bashLauncher) WithRemoteControl(sessionName string) (AgentLauncher, bool) {
	return b, false
}

func (b bashLauncher) SupportedModels() []string { return nil }

// A bash session gets the codex, opencode, and claude container setup so
// any of those agents can be run from it.
func (b bashLauncher) ContainerEnv() map[string]string { return claudeLauncher{}.ContainerEnv() }

func (b bashLauncher) ContainerMounts(logger zerolog.Logger, provider env.Provider) ([]string, error) {
	var opts []string
	for _, launcher := range []AgentLauncher{
		codexLauncher{},
		opencodeLauncher{},
		claudeLauncher{},
	} {
		mounts, err := launcher.ContainerMounts(logger, provider)
		if err != nil {
			return nil, err
		}
		opts = slices.Concat(opts, mounts)
	}
	return opts, nil
}
