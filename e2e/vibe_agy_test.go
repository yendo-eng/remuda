package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/e2e/testutils"
	"github.com/yendo-eng/remuda/internal/docker"
	"github.com/yendo-eng/remuda/internal/session"
)

func TestVibeAgyContainer(t *testing.T) {
	t.Parallel()

	h := testutils.NewHarness(t,
		testutils.WithDocker(&docker.Mock{Running: true}),
	)
	workspace := h.InitWorkspace("org", "repo", "wk-agy-container")
	h.SetWorkingDir(h.ReposBaseDir)
	h.SetEnv("GH_TOKEN", "gh-token")
	h.SetEnv("SSH_AUTH_SOCK", "")
	geminiDir := filepath.Join(h.HomeDir, ".gemini")
	require.NoError(t, os.MkdirAll(geminiDir, 0o700))

	h.RunOK(
		"vibe",
		"--in", workspace,
		"--isolation",
		"--isolation-image", "ghcr.io/acme/vibe-dev:latest",
		"--agent", "agy",
		"--model", "gemini-4-neon-high",
		"--reasoning-level", "max",
		"--yolo",
		"verify agy container integration",
	)

	recorded := requireMockMultiplexer(t, h).FindSession(session.SessionNameFromWorkspaceName(workspace))
	require.NotNil(t, recorded, "expected detached session to be created")
	require.Contains(t, recorded.CommandRan, "'-v' '"+geminiDir+":/root/.gemini:rw'")
	require.Contains(t, recorded.CommandRan, "'-e' 'GEMINI_API_KEY'")
	require.Contains(t, recorded.CommandRan, "'-e' 'AGY_CLI_DISABLE_AUTO_UPDATE'")
	value, ok := sessionEnvValue(recorded.StartEnv, "AGY_CLI_DISABLE_AUTO_UPDATE")
	require.True(t, ok)
	require.Equal(t, "true", value)
	require.Contains(t, recorded.CommandRan,
		`agy --model '\''gemini-4-neon-high'\'' --dangerously-skip-permissions --effort '\''max'\'' --prompt-interactive '\''verify agy container integration'\''`)
}
