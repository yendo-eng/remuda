package agentlauncher

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopilotLauncher(t *testing.T) {
	t.Parallel()

	newLauncher := func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher {
		t.Helper()
		l, _, err := ParseWithReasoning(string(AgentCopilot), model, reasoningLevel, yolo)
		require.NoError(t, err)
		return l
	}
	resumeLauncher := func(t *testing.T, model, reasoningLevel string, yolo bool) AgentLauncher {
		t.Helper()
		l, err := Resume(string(AgentCopilot), model, reasoningLevel, yolo)
		require.NoError(t, err)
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
		wantEnv        map[string]string
	}{
		{
			name:     "seeds interactive prompt with agent default model",
			build:    newLauncher,
			prompt:   "fix it",
			wantArgs: []string{"--interactive", "fix it"},
		},
		{
			name:     "empty prompt omits interactive flag",
			build:    newLauncher,
			model:    ModelAgentDefault,
			wantArgs: []string{},
		},
		{
			name:           "passes model and reasoning effort",
			build:          newLauncher,
			model:          "gpt-6-sol",
			reasoningLevel: "high",
			prompt:         "fix it",
			wantArgs:       []string{"--model", "gpt-6-sol", "--reasoning-effort", "high", "--interactive", "fix it"},
		},
		{
			name:     "yolo allows all and trusts the working directory",
			build:    newLauncher,
			yolo:     true,
			prompt:   "fix it",
			wantArgs: []string{"--allow-all", "--interactive", "fix it"},
			wantEnv:  map[string]string{"COPILOT_ALLOW_ALL": "true"},
		},
		{
			name:     "resume continues the latest session for the working directory",
			build:    resumeLauncher,
			model:    "gpt-6-sol",
			yolo:     true,
			prompt:   "keep going",
			wantArgs: []string{"--continue", "--model", "gpt-6-sol", "--allow-all", "--interactive", "keep going"},
			wantEnv:  map[string]string{"COPILOT_ALLOW_ALL": "true"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l := tt.build(t, tt.model, tt.reasoningLevel, tt.yolo)
			require.Equal(t, "copilot", l.Name())
			require.Equal(t, tt.wantArgs, l.Arguments(tt.prompt))
			require.Equal(t, tt.wantEnv, l.Environment())
		})
	}
}

func TestCopilotLauncher_CommandQuotesPrompt(t *testing.T) {
	t.Parallel()

	l := Copilot("", false, "")
	require.Equal(t, "copilot '--foo' --interactive 'don'\\''t stop'", l.Command("don't stop", "--foo"))
}
