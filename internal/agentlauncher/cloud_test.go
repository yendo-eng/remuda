package agentlauncher

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithCloud_CodexArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		environment string
		want        []string
	}{
		{
			name: "default environment",
			want: []string{"--model", "gpt-5.5", "--cloud", "--foo", "--", "fix it"},
		},
		{
			name:        "saved environment",
			environment: "env_abc",
			want:        []string{"--model", "gpt-5.5", "--cloud", "--env", "env_abc", "--foo", "--", "fix it"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			launcher := Codex("gpt-5.5", false, "")
			cloud, applied := launcher.WithCloud(tt.environment)
			require.True(t, applied)
			require.Equal(t, tt.want, cloud.Arguments("fix it", "--foo"))
			require.NotContains(t, launcher.Arguments("fix it", "--foo"), "--cloud")
		})
	}
}

func TestWithCloud_UnsupportedLaunchersAreUnchanged(t *testing.T) {
	t.Parallel()

	tests := map[string]AgentLauncher{
		"claude":   Claude("", false, ""),
		"opencode": OpenCode("openai/gpt-5.5"),
		"copilot":  Copilot("", false, ""),
		"agy":      Agy("", false, ""),
		"bash":     Bash(),
		"debug":    Debug(),
		"custom":   Custom("my-agent"),
	}
	for name, launcher := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, applied := launcher.WithCloud("env_abc")
			require.False(t, applied)
			require.Equal(t, launcher.Command("prompt"), got.Command("prompt"))
		})
	}
}
