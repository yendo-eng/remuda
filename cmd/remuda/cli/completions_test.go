package cli_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/cmd/remuda/cli"
	"github.com/yendo-eng/remuda/internal"
	"github.com/yendo-eng/remuda/internal/agentlauncher"
	"github.com/yendo-eng/remuda/internal/enums"
	"github.com/yendo-eng/remuda/internal/github"
)

// runComplete drives cobra's __complete protocol through the real CLI stack
// and returns the completion candidates.
func runComplete(t *testing.T, env cli.EnvMap, home string, args ...string) []string {
	t.Helper()
	github.ResetRepoAliases()
	t.Cleanup(github.ResetRepoAliases)

	var stdout, stderr bytes.Buffer
	ctx := cli.NewContext(
		context.Background(),
		internal.Remuda{IO: internal.IO{Out: &stdout, Err: &stderr}},
		cli.WithEnv(env),
		cli.WithHomeDir(home),
		cli.WithWorkingDir(home),
	)
	err := cli.Run(ctx, append([]string{"__complete"}, args...))
	require.NoError(t, err, stderr.String())

	var candidates []string
	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		// Strip completion descriptions ("candidate\tdescription").
		if idx := strings.IndexByte(line, '\t'); idx != -1 {
			line = line[:idx]
		}
		candidates = append(candidates, line)
	}
	return candidates
}

func runCompleteDirective(t *testing.T, env cli.EnvMap, home string, args ...string) cobra.ShellCompDirective {
	t.Helper()
	github.ResetRepoAliases()
	t.Cleanup(github.ResetRepoAliases)

	var stdout, stderr bytes.Buffer
	ctx := cli.NewContext(
		context.Background(),
		internal.Remuda{IO: internal.IO{Out: &stdout, Err: &stderr}},
		cli.WithEnv(env),
		cli.WithHomeDir(home),
		cli.WithWorkingDir(home),
	)
	err := cli.Run(ctx, append([]string{"__complete"}, args...))
	require.NoError(t, err, stderr.String())

	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, ":") {
			continue
		}
		directive, err := strconv.Atoi(strings.TrimPrefix(line, ":"))
		require.NoError(t, err)
		return cobra.ShellCompDirective(directive)
	}

	require.FailNow(t, "completion did not return a directive")
	return cobra.ShellCompDirectiveError
}

func writeCompletionConfig(t *testing.T, home, content string) {
	t.Helper()
	configPath := filepath.Join(home, ".config", "remuda", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(configPath), 0o755))
	require.NoError(t, os.WriteFile(configPath, []byte(content), 0o644))
}

func TestCompleteModel_UsesConfigDefaultAgent(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, "version: 1\ndefaults:\n  agent: opencode\n")

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--model", "")

	expected, _, err := agentlauncher.Parse("opencode", "", false)
	require.NoError(t, err)
	require.Equal(t, expected.SupportedModels(), got)
}

func TestCompleteModel_EnvOverridesConfig(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, "version: 1\ndefaults:\n  agent: opencode\n")

	got := runComplete(t, cli.EnvMap{"REMUDA_AGENT": "claude"}, home, "vibe", "--model", "")

	expected, _, err := agentlauncher.Parse("claude", "", false)
	require.NoError(t, err)
	require.Equal(t, expected.SupportedModels(), got)
}

func TestCompleteModel_FlagOverridesEnvAndConfig(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, "version: 1\ndefaults:\n  agent: opencode\n")

	got := runComplete(t, cli.EnvMap{"REMUDA_AGENT": "opencode"}, home,
		"vibe", "--agent", "claude", "--model", "")

	expected, _, err := agentlauncher.Parse("claude", "", false)
	require.NoError(t, err)
	require.Equal(t, expected.SupportedModels(), got)
}

func TestCompleteModel_Copilot(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--agent", "copilot", "--model", "")

	require.Equal(t, []string{
		"claude-fable-5",
		"claude-fable-5.1",
		"claude-fable-5.2",
		"claude-haiku-4.5",
		"claude-haiku-5.5",
		"claude-opus-4.5",
		"claude-opus-4.6",
		"claude-opus-4.7",
		"claude-opus-4.8",
		"claude-opus-4.8-fast",
		"claude-opus-5",
		"claude-opus-5.5",
		"claude-sonnet-4.5",
		"claude-sonnet-4.6",
		"claude-sonnet-5",
		"claude-sonnet-5.5",
		"fusion",
		"gemini-3.1-pro-preview",
		"gemini-3.5-flash",
		"gemini-3.6-flash",
		"gemini-3.7-flash",
		"gemini-3.8-flash",
		"gemini-4-argon",
		"gemini-4-carbon",
		"gemini-4-hydrogen",
		"gemini-4-neon",
		"gpt-5-mini",
		"gpt-5.3-codex",
		"gpt-5.4",
		"gpt-5.4-mini",
		"gpt-5.5",
		"gpt-5.6-luna",
		"gpt-5.6-sol",
		"gpt-5.6-terra",
		"gpt-6-astra",
		"gpt-6-luna",
		"gpt-6-sol",
		"gpt-6.1-sol",
		"gpt-6.1-terra",
		"gpt-6.2-astra",
		"gpt-6.2-sol",
		"grok-4.5",
		"grok-4.6",
		"grok-4.7",
		"kimi-k2.7-code",
		"kimi-k3",
		"mai-code-1.1-flash",
		"mai-code-1.1-flash-picker",
		"mai-code-2",
		"mai-code-2-flash",
	}, got)
}

func TestCompleteAgent_ListsValidAgents(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--agent", "")
	require.Equal(t, []string{"codex", "opencode", "claude", "copilot", "agy", "bash"}, got)
}

func TestCompleteSessionManager_ListsValidMultiplexers(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "--session-manager", "")
	require.Equal(t, enums.ValidMultiplexers, got)

	directive := runCompleteDirective(t, cli.EnvMap{}, home, "--session-manager", "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCompleteExperiments_ListsRegisteredExperiments(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "clone", "--experiments", "")
	require.Equal(t, []string{"use-prompts-context-wrapper", "cow-clone"}, got)
}

func TestCompleteReasoningLevel_UsesConfigDefaults(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, "version: 1\ndefaults:\n  agent: codex\n")

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--reasoning-level", "")
	require.Equal(t, agentlauncher.SuggestedReasoningLevels("codex", agentlauncher.EffectiveModel("codex", "")), got)
	require.Contains(t, got, "max")
	require.Contains(t, got, "ultra")
}

func TestCompleteReasoningLevel_CodexGPT56LunaOffersMaxOnly(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home,
		"vibe", "--agent", "codex", "--model", "gpt-5.6-luna", "--reasoning-level", "")
	require.Contains(t, got, "max")
	require.NotContains(t, got, "ultra")
}

func TestCompleteReasoningLevel_CodexGPT6AstraOffersHighTierLevels(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home,
		"vibe", "--agent", "codex", "--model", "gpt-6-astra", "--reasoning-level", "")
	require.Contains(t, got, "max")
	require.Contains(t, got, "ultra")
}

func TestCompleteReasoningLevel_ClaudeUsesStaticEffortOrder(t *testing.T) {
	home := t.TempDir()
	binDir := filepath.Join(home, "bin")
	require.NoError(t, os.MkdirAll(binDir, 0o755))
	fakeClaude := filepath.Join(binDir, "claude")
	script := []byte("#!/bin/sh\n: > \"$HOME/claude-invoked\"\n")
	require.NoError(t, os.WriteFile(fakeClaude, script, 0o755))

	got := runComplete(t, cli.EnvMap{"HOME": home, "PATH": binDir}, home,
		"vibe", "--agent", "claude", "--reasoning-level", "")
	require.Equal(t, []string{"low", "medium", "high", "xhigh", "max"}, got)
	require.NoFileExists(t, filepath.Join(home, "claude-invoked"))
}

func TestCompleteReasoningLevel_PreservesEffortOrder(t *testing.T) {
	home := t.TempDir()

	directive := runCompleteDirective(t, cli.EnvMap{}, home, "vibe", "--reasoning-level", "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp|cobra.ShellCompDirectiveKeepOrder, directive)
}

func TestCompleteSlugifyReasoningLevel_PreservesEffortOrder(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--slugify-reasoning-level", "")
	require.Equal(t, enums.ValidSlugifyReasoningLevels, got)

	directive := runCompleteDirective(t, cli.EnvMap{}, home, "vibe", "--slugify-reasoning-level", "")
	require.Equal(t, cobra.ShellCompDirectiveNoFileComp|cobra.ShellCompDirectiveKeepOrder, directive)
}

func TestCompleteNoUse_UsesConfigDefaultsAndUseFlags(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, "version: 1\ndefaults:\n  use_prompts: [small-commits]\n")

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--use", "make-pr", "--no-use", "")
	require.ElementsMatch(t, []string{"small-commits", "make-pr"}, got)
}

func TestCompleteNoUse_ExplicitUseReplacesEnvDefaults(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{"REMUDA_USE_PROMPTS": "small-commits"}, home,
		"vibe", "--use", "make-pr", "--no-use", "")
	require.ElementsMatch(t, []string{"make-pr"}, got)
}

func TestCompleteNoUse_NoDefaultsReturnsEmpty(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--no-use", "")
	require.Empty(t, got)
}

func TestCompleteProfileNames_FromConfig(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, `
version: 1
profiles:
  fast:
    model: gpt-5
  review:
    agent: claude
profile_pools:
  review-pool:
    - fast
`)

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--profile", "")
	require.Equal(t, []string{"fast", "review", "review-pool"}, got)
}

func TestCompleteRepoAliases_FromConfig(t *testing.T) {
	home := t.TempDir()
	writeCompletionConfig(t, home, `
version: 1
repos:
  aliases:
    utils: https://github.com/acme/utils.git
    widgets: https://github.com/acme/widgets.git
`)

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--repo", "")
	require.Equal(t, []string{"utils", "widgets"}, got)
}

func TestCompletePromptNames_ReturnsAllPrompts(t *testing.T) {
	home := t.TempDir()

	got := runComplete(t, cli.EnvMap{}, home, "vibe", "--use", "")
	require.Contains(t, got, "small-commits")
	require.Contains(t, got, "make-pr")
}

func TestCompleteUsePosition_ReturnsValidValues(t *testing.T) {
	home := t.TempDir()

	tests := []struct {
		name string
		args []string
	}{
		{name: "vibe", args: []string{"vibe"}},
		{name: "vibe-check", args: []string{"vibe-check"}},
		{name: "session resume", args: []string{"session", "resume"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := runComplete(t, cli.EnvMap{}, home, append(test.args, "--use-position", "")...)
			require.Equal(t, []string{"before", "after"}, got)
		})
	}
}

func TestCompletionsCmd_GeneratesBashScript(t *testing.T) {
	home := t.TempDir()

	var stdout, stderr bytes.Buffer
	ctx := cli.NewContext(
		context.Background(),
		internal.Remuda{IO: internal.IO{Out: &stdout, Err: &stderr}},
		cli.WithEnv(cli.EnvMap{}),
		cli.WithHomeDir(home),
		cli.WithWorkingDir(home),
	)
	require.NoError(t, cli.Run(ctx, []string{"completions", "bash"}))
	require.Contains(t, stdout.String(), "remuda")
	require.Contains(t, stdout.String(), "__remuda")
}
