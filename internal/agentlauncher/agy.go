package agentlauncher

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog"
	"github.com/yendo-eng/remuda/internal/env"
)

// Model IDs are from `agy models` in Antigravity CLI 1.5.30. Availability can
// vary by account.
var agySupportedModels = []string{
	"gemini-4-neon-high",
	"gemini-4-neon-xhigh",
	"gemini-4-neon-medium",
	"gemini-4-neon-low",
	"gemini-4-carbon-high",
	"gemini-4-carbon-medium",
	"gemini-4-carbon-low",
	"gemini-4-hydrogen-high",
	"gemini-4-hydrogen-xhigh",
	"gemini-4-hydrogen-medium",
	"gemini-4-hydrogen-low",
	"gemini-4-argon-high",
	"gemini-4-argon-medium",
	"gemini-4-argon-low",
	"gemini-3.8-flash-high",
	"gemini-3.8-flash-medium",
	"gemini-3.8-flash-low",
	"gemini-3.7-flash-high",
	"gemini-3.7-flash-medium",
	"gemini-3.7-flash-low",
	"gemini-3.6-flash-high",
	"gemini-3.6-flash-medium",
	"gemini-3.6-flash-low",
	"gemini-3.1-pro-high",
	"gemini-3.1-pro-low",
}

// agyLauncher builds the command for the Google Antigravity CLI.
type agyLauncher struct {
	Model          string
	Yolo           bool
	ReasoningLevel string
	RemoteControl  bool
	prefix         []string
}

func Agy(model string, yolo bool, reasoningLevel string) AgentLauncher {
	return agyLauncher{
		Model:          model,
		Yolo:           yolo,
		ReasoningLevel: reasoningLevel,
	}
}

func (a agyLauncher) Name() string { return "agy" }

func (a agyLauncher) Arguments(prompt string, extraArgs ...string) []string {
	return a.launch(prompt, extraArgs...).argv()
}

func (agyLauncher) Environment() map[string]string { return nil }

func (a agyLauncher) Command(prompt string, extraArgs ...string) string {
	return a.launch(prompt, extraArgs...).command()
}

func (a agyLauncher) launch(prompt string, extraArgs ...string) launch {
	command := launch{executable: "agy"}
	command.raw(a.prefix...)
	if a.Model != "" && a.Model != ModelAgentDefault {
		command.raw("--model")
		command.quoted(a.Model)
	}
	if a.Yolo {
		command.raw("--dangerously-skip-permissions")
	}
	if strings.TrimSpace(a.ReasoningLevel) != "" {
		command.raw("--effort")
		command.quoted(a.ReasoningLevel)
	}
	if a.RemoteControl {
		command.raw("--remote-control")
	}
	command.quoted(extraArgs...)
	if strings.TrimSpace(prompt) != "" {
		command.raw("--prompt-interactive")
		command.quoted(prompt)
	}
	return command
}

func (a agyLauncher) WithCloud(string, string) (AgentLauncher, bool) {
	return a, false
}

// WithRemoteControl ignores sessionName: agy's --remote-control takes no name.
func (a agyLauncher) WithRemoteControl(string) (AgentLauncher, bool) {
	a.RemoteControl = true
	return a, true
}

func (agyLauncher) SupportedModels() []string {
	return append([]string(nil), agySupportedModels...)
}

// ContainerEnv disables auto-update because the container's agy install is
// pinned by its image and discarded with it.
func (agyLauncher) ContainerEnv() map[string]string {
	return map[string]string{
		"GEMINI_API_KEY":              "",
		"AGY_CLI_DISABLE_AUTO_UPDATE": "true",
	}
}

// ContainerMounts returns docker mount options that expose host agy auth,
// settings and conversations in the container, when available.
func (agyLauncher) ContainerMounts(logger zerolog.Logger, provider env.Provider) ([]string, error) {
	home, err := hostHome(provider)
	if err != nil {
		return nil, nil
	}
	return bindIfExists(logger, filepath.Join(home, ".gemini"), "/root/.gemini", "rw", fs.FileMode.IsDir), nil
}
