package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/internal"
	"github.com/yendo-eng/remuda/internal/session"
	"github.com/yendo-eng/remuda/internal/testutils"
	shellutil "github.com/yendo-eng/remuda/internal/util/shell"
)

func runVibeWithConfig(t *testing.T, configYAML string, args ...string) string {
	command, err := runVibeWithConfigAndEnv(t, configYAML, nil, args...)
	require.NoError(t, err)
	return command
}

func runVibeWithConfigAndEnv(t *testing.T, configYAML string, env EnvMap, args ...string) (string, error) {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte(configYAML), 0o644))

	base := t.TempDir()
	workspace := filepath.Join(base, "owner", "repo", "wk")
	require.NoError(t, os.MkdirAll(workspace, 0o755))

	mgr := &testutils.MockMultiplexer{MultiplexerName: string(session.MultiplexerTmux)}
	remuda := internal.NewRemuda(internal.Config{ReposBaseDir: base})
	remuda.Git = noopGit{}

	ctx := NewContext(
		context.Background(),
		remuda,
		WithEnv(withConfigPath(env, configPath)),
		WithHomeDir(t.TempDir()),
		WithWorkingDir(t.TempDir()),
	)
	ctx.MultiplexerFactory = func(name session.SupportedMultiplexer, _ zerolog.Logger) session.Multiplexer {
		return mgr
	}

	runArgs := []string{"vibe", "--in", workspace}
	runArgs = append(runArgs, args...)
	if err := Run(ctx, runArgs); err != nil {
		return "", err
	}
	require.NotEmpty(t, mgr.LastStart.Command)
	return mgr.LastStart.Command, nil
}

func withConfigPath(env EnvMap, configPath string) EnvMap {
	result := EnvMap{"REMUDA_CONFIG": configPath}
	for name, value := range env {
		result[name] = value
	}
	return result
}

func TestVibe_ProfilePools(t *testing.T) {
	t.Parallel()
	configYAML := `version: 1
profiles:
  fast:
    agent: codex
    model: gpt-5.6-luna
profile_pools:
  review:
    - fast
per_repo:
  owner/repo:
    profile: review
`
	tests := []struct {
		name string
		env  EnvMap
		args []string
	}{
		{name: "flag", args: []string{"--profile", "review", "hello"}},
		{name: "environment", env: EnvMap{"REMUDA_PROFILE": "review"}, args: []string{"hello"}},
		{name: "per repo", args: []string{"hello"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			command, err := runVibeWithConfigAndEnv(t, configYAML, tt.env, tt.args...)
			require.NoError(t, err)
			require.Contains(t, command, "--model 'gpt-5.6-luna'")
		})
	}
}

func TestVibe_UnknownProfileErrors(t *testing.T) {
	t.Parallel()
	_, err := runVibeWithConfigAndEnv(t, "version: 1\n", nil, "--profile", "missing", "hello")
	require.ErrorContains(t, err, `unknown profile or pool "missing"`)
}

func TestVibe_AgentArgsFromGlobalConfig(t *testing.T) {
	startCmd := runVibeWithConfig(t, `
version: 1
defaults:
  agent_args:
    codex:
      - --global-arg
`, "hello")

	require.Contains(t, startCmd, "'--global-arg' -- 'hello'")
}

func TestVibe_AgentArgsPerRepoOverrideReplacesGlobalForAgent(t *testing.T) {
	startCmd := runVibeWithConfig(t, `
version: 1
defaults:
  agent_args:
    codex:
      - --global-arg
per_repo:
  owner/repo:
    defaults:
      agent_args:
        codex:
          - --repo-arg
`, "hello")

	require.Contains(t, startCmd, "'--repo-arg' -- 'hello'")
	require.NotContains(t, startCmd, "--global-arg")
}

func TestVibe_AgentArgsCLIFLagsAppendToConfig(t *testing.T) {
	startCmd := runVibeWithConfig(t, `
version: 1
defaults:
  agent_args:
    codex:
      - --config-arg
`, "--agent-arg=--cli-arg-1", "--agent-arg=--cli-arg-2", "hello")

	require.Contains(t, startCmd, "'--config-arg' '--cli-arg-1' '--cli-arg-2' -- 'hello'")
}

func TestVibe_AgentArgsIgnoredWhenAgentCmdSet(t *testing.T) {
	startCmd := runVibeWithConfig(t, `
version: 1
defaults:
  agent_args:
    codex:
      - --config-arg
`, "--agent-cmd", "echo", "--agent-arg=--cli-arg-1", "hello")

	require.Contains(t, startCmd, "&& echo 'hello'")
	require.NotContains(t, startCmd, "--config-arg")
	require.NotContains(t, startCmd, "--cli-arg-1")
}

func TestVibe_AgentArgsCLIVerbatimForCommaSpaceAndMetacharacters(t *testing.T) {
	startCmd := runVibeWithConfig(
		t,
		`version: 1`,
		"--agent-arg=--config=a,b",
		"--agent-arg=--label=hello world",
		"--agent-arg=--danger=$(echo hi);true",
		"hello",
	)

	require.Contains(t, startCmd, shellutil.SingleQuote("--config=a,b"))
	require.Contains(t, startCmd, shellutil.SingleQuote("--label=hello world"))
	require.Contains(t, startCmd, shellutil.SingleQuote("--danger=$(echo hi);true"))
	require.NotContains(t, startCmd, "'b'")
}
