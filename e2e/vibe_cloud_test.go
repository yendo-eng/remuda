package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/e2e/testutils"
	"github.com/yendo-eng/remuda/internal"
	"github.com/yendo-eng/remuda/internal/docker"
	"github.com/yendo-eng/remuda/internal/github"
	"github.com/yendo-eng/remuda/internal/session"
)

func TestVibeCloud(t *testing.T) {
	t.Parallel()

	// A profile enabling isolation is overridden by cloud mode rather than
	// rejected, since only an explicit --isolation contradicts --cloud.
	const config = `
version: 1
profiles:
  cloudy:
    agent: codex
    cloud: true
    cloud_environment: env_profile
    isolation:
      enabled: true
      image: vibe-dev
`

	tests := []struct {
		name        string
		args        []string
		wantCommand string
		wantEnv     string
	}{
		{
			name:        "default environment",
			args:        []string{"--agent", "codex", "--model", "agent-default", "--cloud"},
			wantCommand: "codex --cloud -- 'hello'",
		},
		{
			name:        "cloud environment flag",
			args:        []string{"--agent", "codex", "--model", "agent-default", "--cloud", "--cloud-environment", "env_abc"},
			wantCommand: "codex --cloud --env 'env_abc' -- 'hello'",
			wantEnv:     "env_abc",
		},
		{
			name:        "profile enables cloud over its isolation",
			args:        []string{"--profile", "cloudy", "--model", "agent-default"},
			wantCommand: "codex --cloud --env 'env_profile' -- 'hello'",
			wantEnv:     "env_profile",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			remoteURL := testutils.InitTestRemote(t)
			h := testutils.NewHarness(t, testutils.WithDocker(&docker.Mock{Running: true}))
			h.SetEnv("REMUDA_CONFIG", writeTempConfigFile(t, config))
			sessionMgr := requireMockMultiplexer(t, h)

			args := append([]string{"vibe", "--name", "wk-cloud", "--repo-url", remoteURL}, tt.args...)
			h.RunOK(append(args, "hello")...)

			org, repo, err := github.ParseRepo(remoteURL)
			require.NoError(t, err)
			workspace := filepath.Join(h.ReposBaseDir, org, repo, "wk-cloud")
			sessionName := session.SessionNameFromWorkspaceName(workspace)

			recorded := sessionMgr.FindSession(sessionName)
			require.NotNil(t, recorded, "expected detached session to be created")
			require.Contains(t, recorded.CommandRan, tt.wantCommand)
			require.NotContains(t, recorded.CommandRan, "docker run")

			// The branch is pushed so the cloud can check it out.
			remotePath := strings.TrimPrefix(remoteURL, "file://")
			testutils.RunGit(t, ".", "--git-dir", remotePath, "rev-parse", "--verify", "refs/heads/wk-cloud")

			manifest, ok, err := internal.ReadSessionManifest(workspace)
			require.NoError(t, err)
			require.True(t, ok)
			require.True(t, *manifest.Defaults.Cloud)
			require.Equal(t, tt.wantEnv, *manifest.Defaults.CloudEnvironment)
			require.False(t, *manifest.Defaults.Isolation.Enabled)
		})
	}
}

func TestVibeCloudRejectsUnsupportedLaunches(t *testing.T) {
	t.Parallel()

	const config = `
version: 1
profiles:
  cloudy-claude:
    agent: claude
    cloud: true
`
	const claudeErr = `cloud launch is not supported for agent "claude": Claude cloud sessions can't be attached to from the terminal yet; use --agent codex`

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "claude via flag",
			args:    []string{"--agent", "claude", "--cloud"},
			wantErr: claudeErr,
		},
		{
			name:    "claude via profile",
			args:    []string{"--profile", "cloudy-claude"},
			wantErr: claudeErr,
		},
		{
			name:    "unsupported agent",
			args:    []string{"--agent", "copilot", "--cloud"},
			wantErr: `cloud launch is not supported for agent "copilot"`,
		},
		{
			name:    "custom agent command",
			args:    []string{"--agent-cmd", "my-agent", "--cloud"},
			wantErr: "cloud launch is not supported",
		},
		{
			name:    "explicit isolation",
			args:    []string{"--agent", "codex", "--cloud", "--isolation", "--isolation-image", "vibe-dev"},
			wantErr: "cannot be combined with --isolation",
		},
		{
			name:    "remote control",
			args:    []string{"--agent", "codex", "--cloud", "--remote"},
			wantErr: "cannot be combined with --remote",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			remoteURL := testutils.InitTestRemote(t)
			h := testutils.NewHarness(t, testutils.WithDocker(&docker.Mock{Running: true}))
			h.SetEnv("REMUDA_CONFIG", writeTempConfigFile(t, config))
			requireMockMultiplexer(t, h)

			args := append([]string{"vibe", "--name", "wk-cloud", "--repo-url", remoteURL}, tt.args...)
			res := h.Run(append(args, "hello")...)
			require.ErrorContains(t, res.Err, tt.wantErr)

			// Rejected before anything is cloned or pushed.
			org, repo, err := github.ParseRepo(remoteURL)
			require.NoError(t, err)
			_, err = os.Stat(filepath.Join(h.ReposBaseDir, org, repo, "wk-cloud"))
			require.ErrorIs(t, err, os.ErrNotExist)
			remotePath := strings.TrimPrefix(remoteURL, "file://")
			require.Empty(t, testutils.RunGit(t, ".", "--git-dir", remotePath, "for-each-ref", "refs/heads/wk-cloud"))
		})
	}
}

func TestSessionResumeRejectsCloudSession(t *testing.T) {
	t.Parallel()
	remoteURL := testutils.InitTestRemote(t)
	h := testutils.NewHarness(t)
	sessionMgr := requireMockMultiplexer(t, h)

	h.RunOK("vibe", "--name", "wk-cloud", "--repo-url", remoteURL, "--agent", "codex", "--no-isolation", "--cloud", "hello")

	org, repo, err := github.ParseRepo(remoteURL)
	require.NoError(t, err)
	workspace := filepath.Join(h.ReposBaseDir, org, repo, "wk-cloud")
	sessionName := session.SessionNameFromWorkspaceName(workspace)
	require.NoError(t, sessionMgr.Kill(sessionName))

	res := h.Run("session", "resume", workspace)
	require.EqualError(t, res.Err,
		"session "+sessionName+" runs in codex cloud; resuming cloud sessions isn't supported yet (rm-l9n3)")
	require.Nil(t, sessionMgr.FindSession(sessionName), "expected no local resume to be launched")
}
