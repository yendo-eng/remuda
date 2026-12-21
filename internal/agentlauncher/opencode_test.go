package agentlauncher

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/internal/env"
)

func TestOpenCodeLauncher_Command_DefaultModel(t *testing.T) {
	l, resolved, err := Parse(string(AgentOpenCode), "", false)
	require.NoError(t, err)
	require.Equal(t, DefaultModel(string(AgentOpenCode)), resolved)
	require.Equal(t, "opencode --prompt 'line 1\nline 2'", l.Command("line 1\nline 2"))
}

func TestOpenCodeLauncher_Command_AgentDefaultOmitsModelFlag(t *testing.T) {
	l, resolved, err := Parse(string(AgentOpenCode), ModelAgentDefault, false)
	require.NoError(t, err)
	require.Equal(t, ModelAgentDefault, resolved)
	require.Equal(t, "opencode --prompt 'line 1\nline 2'", l.Command("line 1\nline 2"))
	require.Empty(t, l.Environment())
}

func TestOpenCodeLauncher_EnvironmentContainsJSONModelConfig(t *testing.T) {
	t.Parallel()

	l := OpenCode("openai/gpt-5#variant")
	require.Equal(t, map[string]string{
		"OPENCODE_CONFIG_CONTENT": `{"model":"openai/gpt-5#variant"}`,
	}, l.Environment())
}

func TestOpenCodeLauncher_Yolo(t *testing.T) {
	t.Parallel()

	l, _, err := Parse(string(AgentOpenCode), "openai/gpt-5", true)
	require.NoError(t, err)
	require.Equal(t, []string{"--dangerously-skip-permissions"}, l.Arguments(""))
}

func TestOpenCodeLauncher_Command_WithModelAndQuotes(t *testing.T) {
	l := OpenCode("openai/gpt-5#variant")
	got := l.Command("don't stop")
	require.Equal(t, "opencode --prompt 'don'\\''t stop'", got)
}

func TestOpenCodeLauncher_Command_ExtraArgsBeforePrompt(t *testing.T) {
	l := OpenCode("gpt-4o")
	got := l.Command("hello", "--foo", "--bar")
	require.Equal(t, "opencode '--foo' '--bar' --prompt 'hello'", got)
}

func TestOpenCodeLauncher_Arguments(t *testing.T) {
	l := OpenCode("openai/gpt-5")
	require.Equal(t, []string{
		"--foo",
		"--prompt", "fix it",
	}, l.Arguments("fix it", "--foo"))
}

func TestOpenCodeLauncher_Resume(t *testing.T) {
	t.Parallel()

	l, err := Resume(string(AgentOpenCode), "openai/gpt-5", "", true)
	require.NoError(t, err)
	require.Equal(t, []string{
		"--continue",
		"--dangerously-skip-permissions",
		"--prompt", "keep going",
	}, l.Arguments("keep going"))
	require.Equal(t, map[string]string{
		"OPENCODE_CONFIG_CONTENT": `{"model":"openai/gpt-5"}`,
	}, l.Environment())
}

func TestBuildOpenCodeStateMountOpts_LinuxPath(t *testing.T) {
	tmp := t.TempDir()
	stateDir := filepath.Join(tmp, ".local", "share", "opencode")
	require.NoError(t, os.MkdirAll(stateDir, 0o755))

	opts := buildOpenCodeStateMountOpts(zerolog.Nop(), "linux", tmp)
	require.Equal(t, []string{"-v", stateDir + ":/root/.local/share/opencode:rw"}, opts)
}

func TestBuildOpenCodeStateMountOpts_MacPath(t *testing.T) {
	tmp := t.TempDir()
	stateDir := filepath.Join(tmp, "Library", "Application Support", "opencode")
	require.NoError(t, os.MkdirAll(stateDir, 0o755))

	opts := buildOpenCodeStateMountOpts(zerolog.Nop(), "darwin", tmp)
	require.Equal(t, []string{"-v", stateDir + ":/root/.local/share/opencode:rw"}, opts)
}

func TestBuildOpenCodeStateMountOpts_CreatesPreferredDir(t *testing.T) {
	t.Run("linux", func(t *testing.T) {
		tmp := t.TempDir()
		stateDir := filepath.Join(tmp, ".local", "share", "opencode")

		opts := buildOpenCodeStateMountOpts(zerolog.Nop(), "linux", tmp)
		require.Equal(t, []string{"-v", stateDir + ":/root/.local/share/opencode:rw"}, opts)
		require.DirExists(t, stateDir)
	})

	t.Run("darwin", func(t *testing.T) {
		tmp := t.TempDir()
		stateDir := filepath.Join(tmp, "Library", "Application Support", "opencode")

		opts := buildOpenCodeStateMountOpts(zerolog.Nop(), "darwin", tmp)
		require.Equal(t, []string{"-v", stateDir + ":/root/.local/share/opencode:rw"}, opts)
		require.DirExists(t, stateDir)
	})
}

func TestOpenCodeConfigMountOpts(t *testing.T) {
	t.Parallel()

	tcs := []struct {
		name  string
		dirs  []string
		files []string
		want  []string
	}{
		{
			name:  "all present",
			dirs:  []string{"plugins", "skills", "node_modules"},
			files: []string{"opencode.json", "package.json", "AGENTS.md"},
			want:  []string{"plugins", "skills", "opencode.json", "package.json", "node_modules", "AGENTS.md"},
		},
		{
			name:  "partial",
			dirs:  []string{"plugins"},
			files: []string{"opencode.json"},
			want:  []string{"plugins", "opencode.json"},
		},
		{
			name:  "wrong type skipped",
			dirs:  []string{"opencode.json"},
			files: nil,
			want:  nil,
		},
		{name: "missing", dirs: nil, files: nil, want: nil},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			configDir := filepath.Join(t.TempDir(), ".config", "opencode")
			for _, d := range tc.dirs {
				require.NoError(t, os.MkdirAll(filepath.Join(configDir, d), 0o755))
			}
			require.NoError(t, os.MkdirAll(configDir, 0o755))
			for _, f := range tc.files {
				require.NoError(t, os.WriteFile(filepath.Join(configDir, f), []byte("{}"), 0o644))
			}

			var want []string
			for _, name := range tc.want {
				want = append(want, "-v", filepath.Join(configDir, name)+":/root/.config/opencode/"+name+":ro")
			}
			require.Equal(t, want, openCodeConfigMountOpts(zerolog.Nop(), configDir))
		})
	}
}

func TestOpenCodeLauncher_ContainerMounts_IncludesConfigAndState(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	pluginsDir := filepath.Join(home, ".config", "opencode", "plugins")
	require.NoError(t, os.MkdirAll(pluginsDir, 0o755))

	opts, err := opencodeLauncher{Model: ""}.ContainerMounts(zerolog.Nop(), env.StaticProvider{HomeDir: home})
	require.NoError(t, err)
	want := append([]string{"-v", pluginsDir + ":/root/.config/opencode/plugins:ro"}, buildOpenCodeStateMountOpts(zerolog.Nop(), runtime.GOOS, home)...)
	require.Equal(t, want, opts)
}
