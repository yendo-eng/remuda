package agentlauncher

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAgyLauncher(t *testing.T) {
	t.Parallel()

	newLauncher := func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher {
		t.Helper()
		l, _, err := ParseWithReasoning(string(AgentAgy), model, reasoningLevel, yolo)
		require.NoError(t, err)
		return l
	}
	resumeLauncher := func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher {
		t.Helper()
		l, err := Resume(string(AgentAgy), model, reasoningLevel, yolo)
		require.NoError(t, err)
		return l
	}
	remoteLauncher := func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher {
		t.Helper()
		l, applied := newLauncher(t, model, reasoningLevel, yolo).WithRemoteControl("org/repo/wk")
		require.True(t, applied)
		return l
	}

	tests := []struct {
		name           string
		build          func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher
		model          string
		reasoningLevel string
		yolo           bool
		prompt         string
		wantArgs       []string
	}{
		{
			name:     "seeds interactive prompt with agent default model",
			build:    newLauncher,
			prompt:   "fix it",
			wantArgs: []string{"--prompt-interactive", "fix it"},
		},
		{
			name:     "empty prompt omits interactive prompt flag",
			build:    newLauncher,
			model:    ModelAgentDefault,
			wantArgs: []string{},
		},
		{
			name:           "passes model, yolo and effort",
			build:          newLauncher,
			model:          "gemini-4-neon-high",
			reasoningLevel: "xhigh",
			yolo:           true,
			prompt:         "fix it",
			wantArgs: []string{
				"--model", "gemini-4-neon-high", "--dangerously-skip-permissions",
				"--effort", "xhigh", "--prompt-interactive", "fix it",
			},
		},
		{
			name:     "remote control takes no session name",
			build:    remoteLauncher,
			prompt:   "fix it",
			wantArgs: []string{"--remote-control", "--prompt-interactive", "fix it"},
		},
		{
			name:     "resume continues the latest conversation",
			build:    resumeLauncher,
			model:    "gemini-4-neon-high",
			yolo:     true,
			prompt:   "keep going",
			wantArgs: []string{"--continue", "--model", "gemini-4-neon-high", "--dangerously-skip-permissions", "--prompt-interactive", "keep going"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l := tt.build(t, tt.model, tt.reasoningLevel, tt.yolo)
			require.Equal(t, "agy", l.Name())
			require.Equal(t, tt.wantArgs, l.Arguments(tt.prompt))
		})
	}
}

func TestAgyLauncher_CommandQuotesPrompt(t *testing.T) {
	t.Parallel()

	l := Agy("", false, "")
	require.Equal(t, "agy '--foo' --prompt-interactive 'don'\\''t stop'", l.Command("don't stop", "--foo"))
}
