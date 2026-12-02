package cli

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewEffectiveConfig_PerRepoOverridesBase(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
defaults:
  agent: codex
  model: base-model
per_repo:
  acme/utils:
    defaults:
      model: repo-model
`)

	eff, err := newEffectiveConfig(cfg, "acme/utils", profileRef{}, nil)
	require.NoError(t, err)
	require.Equal(t, "codex", eff.String("defaults.agent"))
	require.Equal(t, "repo-model", eff.String("defaults.model"))
}

func TestNewEffectiveConfig_PerRepoIsolationOptsAppendToBase(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
defaults:
  isolation:
    opts: ["--base"]
per_repo:
  acme/utils:
    defaults:
      isolation:
        opts: ["--repo"]
`)

	eff, err := newEffectiveConfig(cfg, "acme/utils", profileRef{}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"--base", "--repo"}, eff.Strings("defaults.isolation.opts"))
}

func TestNewEffectiveConfig_PerRepoIsolationOptsReplaceWhenBaseUnset(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
per_repo:
  acme/utils:
    defaults:
      isolation:
        opts: ["--repo"]
`)

	eff, err := newEffectiveConfig(cfg, "acme/utils", profileRef{}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"--repo"}, eff.Strings("defaults.isolation.opts"))
}

func TestNewEffectiveConfig_ProfileOverridesPerRepo(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
defaults:
  agent: codex
profiles:
  fast:
    agent: claude
    no_use: []
per_repo:
  acme/utils:
    defaults:
      agent: opencode
      no_use: [make-pr]
`)

	eff, err := newEffectiveConfig(cfg, "acme/utils", profileRef{Name: "fast"}, nil)
	require.NoError(t, err)
	require.Equal(t, "claude", eff.String("defaults.agent"))
	require.Empty(t, eff.Strings("defaults.no_use"))
}

func TestApplyRepoOverlays_ResolvesProfilePoolOnce(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
profiles:
  fast:
    model: gpt-5.6-luna
  strong:
    model: gpt-5.6-astra
profile_pools:
  review:
    - fast
    - strong
`)
	ctx := newTestContextWithEnv(t, EnvMap{})
	newTestInvocation(t, &ctx, cfg, true, []string{"--profile", "review"}, nil)
	picks := 0
	ctx.inv.app.profilePoolPicker = func(profiles []string) string {
		picks++
		require.Equal(t, []string{"fast", "strong"}, profiles)
		return "strong"
	}

	require.NoError(t, ctx.ApplyRepoOverlays("acme/utils"))
	require.Equal(t, "gpt-5.6-astra", ctx.EffectiveConfig().String("defaults.model"))
	require.NoError(t, ctx.ApplyRepoOverlays("acme/utils"))
	require.Equal(t, 1, picks)
}

func TestNewEffectiveConfig_PerRepoAgentArgsReplacePerAgent(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
defaults:
  agent_args:
    codex: ["--global"]
    claude: ["--keep"]
per_repo:
  acme/utils:
    defaults:
      agent_args:
        codex: ["--repo"]
`)

	eff, err := newEffectiveConfig(cfg, "acme/utils", profileRef{}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"--repo"}, effectiveAgentArgsFromKoanf(eff, "codex", nil))
	require.Equal(t, []string{"--keep"}, effectiveAgentArgsFromKoanf(eff, "claude", nil))
	require.Equal(t, []string{"--repo", "--cli"}, effectiveAgentArgsFromKoanf(eff, "codex", []string{"--cli"}))
}

func TestNewEffectiveConfig_UnknownProfileErrors(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, "version: 1\n")

	_, err := newEffectiveConfig(cfg, "", profileRef{Name: "missing"}, nil)
	require.ErrorContains(t, err, `unknown profile or pool "missing"`)

	_, err = newEffectiveConfig(cfg, "", profileRef{Name: "missing", PerRepoSlug: "acme/utils"}, nil)
	require.ErrorContains(t, err, `per_repo["acme/utils"].profile references unknown profile or pool "missing"`)
}

func TestNewEffectiveConfig_ProfileWithoutConfigErrors(t *testing.T) {
	t.Parallel()
	_, err := newEffectiveConfig(nil, "", profileRef{Name: "fast"}, nil)
	require.ErrorContains(t, err, `profile "fast" requested but no config file found`)
}

func TestSelectProfile_Precedence(t *testing.T) {
	t.Parallel()
	cfg := parseTestConfig(t, `
version: 1
profiles:
  fast: {}
  review: {}
per_repo:
  acme/utils:
    profile: review
`)

	// Explicit flag wins.
	got := selectProfile("fast", true, EnvMap{"REMUDA_PROFILE": "review"}, cfg, "acme/utils")
	require.Equal(t, profileRef{Name: "fast"}, got)

	// Env beats per_repo.
	got = selectProfile("", false, EnvMap{"REMUDA_PROFILE": "fast"}, cfg, "acme/utils")
	require.Equal(t, profileRef{Name: "fast"}, got)

	// per_repo profile when nothing else is set.
	got = selectProfile("", false, EnvMap{}, cfg, "acme/utils")
	require.Equal(t, profileRef{Name: "review", PerRepoSlug: "acme/utils"}, got)

	// Nothing selected.
	got = selectProfile("", false, EnvMap{}, cfg, "other/repo")
	require.Equal(t, profileRef{}, got)
}
