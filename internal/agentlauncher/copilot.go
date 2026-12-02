package agentlauncher

import "strings"

// Model IDs are from the host account's `--model` picker in Copilot CLI 1.0.118.
// Availability can vary by account plan and policy.
var copilotSupportedModels = []string{
	"claude-fable-5",
	"claude-fable-5.1",
	"claude-fable-5.2",
	"claude-haiku-4.5",
	"claude-haiku-5.5",
	"claude-opus-4.5",
	"claude-opus-4.6",
	"claude-opus-4.7",
	"claude-opus-4.8",
	"claude-opus-4.8-fast",
	"claude-opus-5",
	"claude-opus-5.5",
	"claude-sonnet-4.5",
	"claude-sonnet-4.6",
	"claude-sonnet-5",
	"claude-sonnet-5.5",
	"fusion",
	"gemini-3.1-pro-preview",
	"gemini-3.5-flash",
	"gemini-3.6-flash",
	"gemini-3.7-flash",
	"gemini-3.8-flash",
	"gemini-4-argon",
	"gemini-4-carbon",
	"gemini-4-hydrogen",
	"gemini-4-neon",
	"gpt-5-mini",
	"gpt-5.3-codex",
	"gpt-5.4",
	"gpt-5.4-mini",
	"gpt-5.5",
	"gpt-5.6-luna",
	"gpt-5.6-sol",
	"gpt-5.6-terra",
	"gpt-6-astra",
	"gpt-6-luna",
	"gpt-6-sol",
	"gpt-6.1-sol",
	"gpt-6.1-terra",
	"gpt-6.2-astra",
	"gpt-6.2-sol",
	"grok-4.5",
	"grok-4.6",
	"grok-4.7",
	"kimi-k2.7-code",
	"kimi-k3",
	"mai-code-1.1-flash",
	"mai-code-1.1-flash-picker",
	"mai-code-2",
	"mai-code-2-flash",
}

// copilotLauncher builds the command for the GitHub Copilot CLI.
type copilotLauncher struct {
	Model          string
	Yolo           bool
	ReasoningLevel string
	prefix         []string
}

func Copilot(model string, yolo bool, reasoningLevel string) AgentLauncher {
	return copilotLauncher{
		Model:          model,
		Yolo:           yolo,
		ReasoningLevel: reasoningLevel,
	}
}

func (c copilotLauncher) Name() string { return "copilot" }

func (c copilotLauncher) Arguments(prompt string, extraArgs ...string) []string {
	return c.launch(prompt, extraArgs...).argv()
}

// Environment trusts the working directory in yolo mode. --allow-all does not
// skip Copilot's folder-trust prompt, and a container's fresh COPILOT_HOME has
// no saved trust, so the seeded prompt would otherwise wait on that prompt.
// Only the exact value "true" grants trust.
func (c copilotLauncher) Environment() map[string]string {
	if !c.Yolo {
		return nil
	}
	return map[string]string{"COPILOT_ALLOW_ALL": "true"}
}

func (c copilotLauncher) Command(prompt string, extraArgs ...string) string {
	return c.launch(prompt, extraArgs...).command()
}

func (c copilotLauncher) launch(prompt string, extraArgs ...string) launch {
	command := launch{executable: "copilot"}
	command.raw(c.prefix...)
	if c.Model != "" && c.Model != ModelAgentDefault {
		command.raw("--model")
		command.quoted(c.Model)
	}
	if c.Yolo {
		command.raw("--allow-all")
	}
	if strings.TrimSpace(c.ReasoningLevel) != "" {
		command.raw("--reasoning-effort")
		command.quoted(c.ReasoningLevel)
	}
	command.quoted(extraArgs...)
	if strings.TrimSpace(prompt) != "" {
		command.raw("--interactive")
		command.quoted(prompt)
	}
	return command
}

func (c copilotLauncher) WithRemoteControl(sessionName string) (AgentLauncher, bool) {
	return c, false
}

func (copilotLauncher) SupportedModels() []string {
	return append([]string(nil), copilotSupportedModels...)
}
