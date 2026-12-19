package agentlauncher

import (
	"strings"

	pkgerrors "github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/yendo-eng/remuda/internal/env"
)

// AgentLauncher builds the concrete shell command for the coding agent.
type AgentLauncher interface {
	Name() string

	// Command builds the command string to launch the agent with the given prompt.
	Command(prompt string, extraArgs ...string) string
	// Arguments returns the argv passed after the agent executable.
	Arguments(prompt string, extraArgs ...string) []string
	// Environment returns the environment variables required by the agent.
	Environment() map[string]string

	// WithRemoteControl enables remote-control launch behavior when supported.
	//
	// The returned bool reports whether remote control was applied by this
	// launcher. Unsupported launchers must return (self, false).
	WithRemoteControl(sessionName string) (AgentLauncher, bool)

	// WithCloud runs the agent in its harness's cloud, named sessionName where
	// the CLI names cloud sessions, on environment when non-empty.
	//
	// The returned bool reports whether cloud mode was applied by this
	// launcher. Unsupported launchers must return (self, false).
	WithCloud(sessionName, environment string) (AgentLauncher, bool)

	// List of models supported by this agent. If nil, all models are supported.
	SupportedModels() []string

	// ContainerEnv returns the environment the agent needs inside a container,
	// keyed by name. Every name is forwarded with docker -e. A non-empty value
	// is set for the launch first; for an empty one, the host's value is
	// forwarded.
	ContainerEnv() map[string]string

	// ContainerMounts returns docker options for mounting the agent's host auth
	// and state into a container.
	ContainerMounts(logger zerolog.Logger, provider env.Provider) ([]string, error)
}

type SupportedAgent string

const (
	AgentCodex    SupportedAgent = "codex"
	AgentClaude   SupportedAgent = "claude"
	AgentOpenCode SupportedAgent = "opencode"
	AgentCopilot  SupportedAgent = "copilot"
	AgentAgy      SupportedAgent = "agy"
	AgentBash     SupportedAgent = "bash"
	AgentDebug    SupportedAgent = "debug"
)

func SupportedAgents() []SupportedAgent {
	return []SupportedAgent{
		AgentCodex,
		AgentClaude,
		AgentOpenCode,
		AgentCopilot,
		AgentAgy,
		AgentBash,
		AgentDebug,
	}
}

var ErrUnsupportedAgent = pkgerrors.New("unsupported agent")

// ModelAgentDefault is a sentinel value meaning "do not pass an explicit model".
// When supplied, Remuda will omit any model flag so the underlying agent CLI
// uses whatever default it chooses.
const ModelAgentDefault = "agent-default"

// DefaultModel returns Remuda's explicit default model for the given agent.
//
// This is intentionally different from the underlying agent CLI's default: Remuda
// prefers to pass an explicit model for determinism, and only relies on the agent
// program's default when ModelAgentDefault is explicitly requested.
func DefaultModel(agent string) string {
	switch SupportedAgent(agent) {
	case AgentCodex:
		return "gpt-6-astra"
	case AgentClaude:
		return ""
	case AgentOpenCode:
		return "openai/gpt-6.2-astra"
	default:
		return ""
	}
}

// EffectiveModel normalizes a model selection for deterministic launches.
//
// - Empty model selects the per-agent DefaultModel.
// - ModelAgentDefault is preserved so launchers can omit model flags.
func EffectiveModel(agent, model string) string {
	if model == ModelAgentDefault {
		return model
	}
	if strings.TrimSpace(model) == "" {
		return DefaultModel(agent)
	}
	return model
}

func Parse(
	agent, model string,
	yolo bool,
) (AgentLauncher, string, error) {
	return ParseWithReasoning(agent, model, "", yolo)
}

func ParseWithReasoning(
	agent, model, reasoningLevel string,
	yolo bool,
) (AgentLauncher, string, error) {
	model = EffectiveModel(agent, model)
	switch SupportedAgent(agent) {
	case AgentCodex:
		return Codex(model, yolo, reasoningLevel), model, nil
	case AgentClaude:
		return Claude(model, yolo, reasoningLevel), model, nil
	case AgentOpenCode:
		return OpenCode(model), model, nil
	case AgentCopilot:
		return Copilot(model, yolo, reasoningLevel), model, nil
	case AgentAgy:
		return Agy(model, yolo, reasoningLevel), model, nil
	case AgentBash:
		return Bash(), model, nil
	case AgentDebug:
		return Debug(), model, nil
	default:
		return nil, "", pkgerrors.Wrapf(ErrUnsupportedAgent, "agent '%s'", agent)
	}
}

// Resume returns a launcher that continues the agent's most recent session.
func Resume(agent, model, reasoningLevel string, yolo bool) (AgentLauncher, error) {
	switch SupportedAgent(agent) {
	case AgentCodex:
		return codexLauncher{
			Model:          model,
			Yolo:           yolo,
			ReasoningLevel: reasoningLevel,
			prefix:         []string{"resume", "--last"},
		}, nil
	case AgentClaude:
		return claudeLauncher{
			Model:          model,
			Yolo:           yolo,
			ReasoningLevel: reasoningLevel,
			prefix:         []string{"--continue"},
		}, nil
	case AgentCopilot:
		return copilotLauncher{
			Model:          model,
			Yolo:           yolo,
			ReasoningLevel: reasoningLevel,
			prefix:         []string{"--continue"},
		}, nil
	case AgentAgy:
		return agyLauncher{
			Model:          model,
			Yolo:           yolo,
			ReasoningLevel: reasoningLevel,
			prefix:         []string{"--continue"},
		}, nil
	default:
		return nil, pkgerrors.Errorf(
			"session resume unsupported for agent %q: resume with --agent codex, claude, copilot or agy, or pass --agent-cmd",
			agent,
		)
	}
}
