package agentlauncher

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithCloud_Arguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		launcher    AgentLauncher
		environment string
		want        []string
	}{
		{
			name:     "claude names the cloud session",
			launcher: Claude("opus", false, ""),
			want:     []string{"--model", "opus", "--cloud", "org/repo/wk", "--foo", "fix it"},
		},
		{
			name:        "claude with a self-hosted environment",
			launcher:    Claude("opus", false, ""),
			environment: "ccpool_123",
			want:        []string{"--model", "opus", "--cloud", "org/repo/wk", "--environment", "ccpool_123", "--foo", "fix it"},
		},
		{
			name:     "codex",
			launcher: Codex("gpt-5.5", false, ""),
			want:     []string{"--model", "gpt-5.5", "--cloud", "--foo", "--", "fix it"},
		},
		{
			name:        "codex with a saved environment",
			launcher:    Codex("gpt-5.5", false, ""),
			environment: "env_abc",
			want:        []string{"--model", "gpt-5.5", "--cloud", "--env", "env_abc", "--foo", "--", "fix it"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cloud, applied := tt.launcher.WithCloud("org/repo/wk", tt.environment)
			require.True(t, applied)
			require.Equal(t, tt.want, cloud.Arguments("fix it", "--foo"))
			require.NotContains(t, tt.launcher.Arguments("fix it", "--foo"), "--cloud")
		})
	}
}

func TestWithCloud_ClaudeCommandQuotesSessionName(t *testing.T) {
	t.Parallel()
	cloud, applied := Claude("", false, "").WithCloud("org/repo/wk", "")
	require.True(t, applied)
	require.Equal(t, "claude --cloud 'org/repo/wk' 'do stuff'", cloud.Command("do stuff"))
}

func TestWithCloud_UnsupportedLaunchersAreUnchanged(t *testing.T) {
	t.Parallel()

	tests := map[string]AgentLauncher{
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
			got, applied := launcher.WithCloud("org/repo/wk", "env_abc")
			require.False(t, applied)
			require.Equal(t, launcher.Command("prompt"), got.Command("prompt"))
		})
	}
}
