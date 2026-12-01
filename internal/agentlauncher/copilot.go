package agentlauncher

import "strings"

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

func (copilotLauncher) SupportedModels() []string { return nil }
