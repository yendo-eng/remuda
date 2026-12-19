package agentlauncher

import (
	"github.com/rs/zerolog"
	"github.com/yendo-eng/remuda/internal/env"
)

// debugLauncher is like the bash launcher, but it runs the prompt itself as
// a command. Useful for e2e testing and debugging.
type debugLauncher struct{}

func Debug() AgentLauncher { return debugLauncher{} }

func (b debugLauncher) Name() string { return "debug" }

func (b debugLauncher) Arguments(_ string, _ ...string) []string { return nil }

func (debugLauncher) Environment() map[string]string { return nil }

func (b debugLauncher) Command(prompt string, extraArgs ...string) string { return prompt }

func (b debugLauncher) WithCloud(string, string) (AgentLauncher, bool) {
	return b, false
}

func (b debugLauncher) WithRemoteControl(sessionName string) (AgentLauncher, bool) {
	return b, false
}

func (b debugLauncher) SupportedModels() []string { return nil }

func (b debugLauncher) ContainerEnv() map[string]string { return nil }

func (b debugLauncher) ContainerMounts(_ zerolog.Logger, _ env.Provider) ([]string, error) {
	return nil, nil
}
