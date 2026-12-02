package cli

import (
	"context"

	"github.com/knadh/koanf/v2"
	"github.com/spf13/cobra"
	"github.com/yendo-eng/remuda/internal"
	"github.com/yendo-eng/remuda/internal/configfile"
	"github.com/yendo-eng/remuda/internal/env"
)

type Context struct {
	ctx                context.Context
	Remuda             internal.Remuda
	ConfigFile         *configfile.V1
	Version            string
	Env                EnvProvider
	MultiplexerFactory MultiplexerFactory
	dirs               contextDirs
	inv                *invocation
}

// invocation carries per-command parse state: which flags were set
// explicitly, the effective (overlay-merged) config view, and the hooks
// needed to re-resolve overlays after interactive repo selection.
type invocation struct {
	app             *app
	cmd             *cobra.Command
	rs              *flagResolution
	eff             *koanf.Koanf
	env             EnvProvider
	slug            string
	profiled        bool
	sessionResume   bool
	selectedProfile profileRef
	resolvedProfile profileRef
}

// FlagExplicit reports whether the user set the flag on the command line
// (as opposed to env/config resolution).
func (c Context) FlagExplicit(name string) bool {
	if c.inv == nil {
		return false
	}
	return c.inv.rs.flagExplicit(name)
}

func (c Context) ExperimentEnabled(name string) bool {
	if c.inv == nil || c.inv.app == nil {
		return false
	}
	return c.inv.app.experiments.ExperimentEnabled(name)
}

// EffectiveConfig is the overlay-merged config view for this invocation.
// Never nil after parsing; empty when no config file was found.
func (c Context) EffectiveConfig() *koanf.Koanf {
	if c.inv == nil || c.inv.eff == nil {
		return koanf.New(".")
	}
	return c.inv.eff
}

// ApplyRepoOverlays re-resolves flags with the per_repo/profile overlays for
// a repo slug discovered mid-run (interactive selection, --pick).
func (c Context) ApplyRepoOverlays(slug string) error {
	return c.applyRepoOverlaysWithManifest(slug, nil, false)
}

func (c Context) applyRepoOverlaysWithManifest(slug string, manifest *configfile.DefaultsV1, manifestLookupComplete bool) error {
	if c.inv == nil {
		return nil
	}
	return c.inv.app.applyRepoOverlaysWithManifest(slug, manifest, manifestLookupComplete)
}

func NewContext(
	ctx context.Context,
	rem internal.Remuda,
	opts ...func(*Context),
) Context {
	cliCtx := Context{
		ctx:    ctx,
		Remuda: rem,
	}

	for _, opt := range opts {
		opt(&cliCtx)
	}

	cliCtx.Env = envOrDefault(cliCtx.Env)
	cliCtx.Remuda.Env = env.NewMutableProvider(contextEnvProvider{
		base: cliCtx.Env,
		dirs: cliCtx.dirs,
	})

	return cliCtx
}

// WithEnv injects an EnvProvider for this CLI invocation.
func WithEnv(env EnvProvider) func(*Context) {
	return func(ctx *Context) {
		ctx.Env = env
	}
}

// WithVersion injects the version string used by --version output.
func WithVersion(version string) func(*Context) {
	return func(ctx *Context) {
		ctx.Version = version
	}
}

// WithWorkingDir overrides the working directory for this CLI invocation.
func WithWorkingDir(dir string) func(*Context) {
	return func(ctx *Context) {
		ctx.dirs.working = fixedPathFor(dir, env.ErrWorkingDirUnavailable)
	}
}

// WithHomeDir overrides the home directory for this CLI invocation.
func WithHomeDir(dir string) func(*Context) {
	return func(ctx *Context) {
		ctx.dirs.home = fixedPathFor(dir, errHomeDirUnavailable)
	}
}
