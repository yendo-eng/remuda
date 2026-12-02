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

func TestVibeCopilotContainer(t *testing.T) {
	t.Parallel()

	setup := func(t *testing.T) (*testutils.Harness, string) {
		h := testutils.NewHarness(t,
			testutils.WithDocker(&docker.Mock{Running: true}),
		)
		workspace := h.InitWorkspace("org", "repo", "wk-copilot-container")
		h.SetWorkingDir(h.ReposBaseDir)
		h.SetEnv("GH_TOKEN", "gh-token")
		h.SetEnv("SSH_AUTH_SOCK", "")
		return h, workspace
	}
	vibeArgs := func(workspace string) []string {
		return []string{
			"vibe",
			"--in", workspace,
			"--isolation",
			"--isolation-image", "ghcr.io/acme/vibe-dev:latest",
			"--agent", "copilot",
			"--model", "gpt-6-sol",
			"--yolo",
			"verify copilot container integration",
		}
	}

	t.Run("mounts host session state when settings are absent and seeds the prompt", func(t *testing.T) {
		t.Parallel()
		h, workspace := setup(t)

		h.RunOK(vibeArgs(workspace)...)

		recorded := requireMockMultiplexer(t, h).FindSession(session.SessionNameFromWorkspaceName(workspace))
		require.NotNil(t, recorded, "expected detached session to be created")

		sessionStateDir := filepath.Join(h.HomeDir, ".copilot", "session-state")
		require.DirExists(t, sessionStateDir)
		require.Contains(t, recorded.CommandRan, "'-v' '"+sessionStateDir+":/root/.copilot/session-state:rw'")
		require.NotContains(t, recorded.CommandRan, "settings.json")
		require.NotContains(t, recorded.CommandRan, ":/root/.copilot:")
		require.Contains(t, recorded.CommandRan, "'-e' 'GH_TOKEN'")
		require.Contains(t, recorded.CommandRan, "'-e' 'COPILOT_ALLOW_ALL'")
		require.Contains(t, recorded.CommandRan,
			`copilot --model '\''gpt-6-sol'\'' --allow-all --interactive '\''verify copilot container integration'\''`)
		value, ok := sessionEnvValue(recorded.StartEnv, "COPILOT_ALLOW_ALL")
		require.True(t, ok)
		require.Equal(t, "true", value)
	})

	t.Run("mounts host settings read-only", func(t *testing.T) {
		t.Parallel()
		h, workspace := setup(t)

		settingsPath := filepath.Join(h.HomeDir, ".copilot", "settings.json")
		require.NoError(t, os.MkdirAll(filepath.Dir(settingsPath), 0o700))
		require.NoError(t, os.WriteFile(settingsPath, []byte(`{"includeCoAuthoredBy":false}`), 0o600))

		h.RunOK(vibeArgs(workspace)...)

		recorded := requireMockMultiplexer(t, h).FindSession(session.SessionNameFromWorkspaceName(workspace))
		require.NotNil(t, recorded, "expected detached session to be created")
		require.Contains(t, recorded.CommandRan, "'-v' '"+settingsPath+":/root/.copilot/settings.json:ro'")
		sessionStatePath := filepath.Join(h.HomeDir, ".copilot", "session-state")
		require.Contains(t, recorded.CommandRan, "'-v' '"+sessionStatePath+":/root/.copilot/session-state:rw'")
		require.NotContains(t, recorded.CommandRan, ":/root/.copilot:")
	})

	t.Run("fails when host settings path is a directory", func(t *testing.T) {
		t.Parallel()
		h, workspace := setup(t)
		settingsPath := filepath.Join(h.HomeDir, ".copilot", "settings.json")
		require.NoError(t, os.MkdirAll(settingsPath, 0o700))

		res := h.Run(vibeArgs(workspace)...)

		require.ErrorContains(t, res.Err, "Copilot settings path")
		require.Nil(t, requireMockMultiplexer(t, h).FindSession(session.SessionNameFromWorkspaceName(workspace)))
	})

	t.Run("fails when the host session state directory cannot be created", func(t *testing.T) {
		t.Parallel()
		h, workspace := setup(t)
		require.NoError(t, os.WriteFile(filepath.Join(h.HomeDir, ".copilot"), nil, 0o600))

		res := h.Run(vibeArgs(workspace)...)

		require.ErrorContains(t, res.Err, "creating Copilot session-state directory")
		require.Nil(t, requireMockMultiplexer(t, h).FindSession(session.SessionNameFromWorkspaceName(workspace)))
	})
}
