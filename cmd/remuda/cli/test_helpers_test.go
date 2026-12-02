package cli

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/yendo-eng/remuda/internal"
	"github.com/yendo-eng/remuda/internal/configfile"
)

func newTestContextWithEnv(t *testing.T, env EnvProvider, opts ...func(*Context)) Context {
	t.Helper()
	options := make([]func(*Context), 0, len(opts)+1)
	if env != nil {
		options = append(options, WithEnv(env))
	}
	options = append(options, opts...)
	return NewContext(context.Background(), internal.Remuda{}, options...)
}

// newTestInvocation builds a minimal parsed-command invocation and attaches
// it to ctx so overlay re-resolution (ApplyRepoOverlays) works in unit
// tests. register, if non-nil, adds extra flags before args are parsed; args
// are what beginResolution snapshots as explicitly-set.
func newTestInvocation(
	t *testing.T, ctx *Context, cfg *configfile.V1, profiled bool, args []string, register func(*cobra.Command, *flagSet),
) {
	t.Helper()
	a := &app{cliCtx: ctx, cfg: cfg, profilePoolPicker: randomProfilePoolPicker}
	cmd := &cobra.Command{Use: "test"}
	fl := newFlagSet(cmd.Flags())
	if profiled {
		var profile string
		registerProfileFlag(cmd, &profile)
	}
	if register != nil {
		register(cmd, fl)
	}
	if args != nil {
		require.NoError(t, cmd.Flags().Parse(args))
	}
	rs, err := beginResolution(fl)
	require.NoError(t, err)
	ctx.inv = &invocation{
		app:      a,
		cmd:      cmd,
		rs:       rs,
		env:      ctx.env(),
		profiled: profiled,
	}
}

// attachTestInvocation gives ctx a minimal parsed-command invocation so
// overlay re-resolution (ApplyRepoOverlays) works in unit tests.
func attachTestInvocation(t *testing.T, ctx *Context, cfg *configfile.V1, profiled bool) {
	t.Helper()
	newTestInvocation(t, ctx, cfg, profiled, nil, nil)
}

// attachTestInvocationWithIsolationFlags is like attachTestInvocation, but
// also registers VibeIsolationOptions so tests can assert that flag-bound
// struct fields (not just the effective config view) are re-resolved by
// overlay re-resolution.
func attachTestInvocationWithIsolationFlags(t *testing.T, ctx *Context, cfg *configfile.V1, profiled bool) *VibeIsolationOptions {
	t.Helper()
	isolation := &VibeIsolationOptions{}
	newTestInvocation(t, ctx, cfg, profiled, nil, func(cmd *cobra.Command, fl *flagSet) {
		isolation.register(cmd, fl)
	})
	return isolation
}

// attachTestInvocationWithFlags registers VibeIsolationOptions and
// ContextEngineeringOptions, parses args (so flags set there are snapshotted
// as explicit by beginResolution), and attaches the resulting invocation to
// ctx. Used to assert that explicitly-set flags survive repeated overlay
// re-resolution passes.
func attachTestInvocationWithFlags(t *testing.T, ctx *Context, cfg *configfile.V1, args []string) (*VibeIsolationOptions, *ContextEngineeringOptions) {
	t.Helper()
	isolation := &VibeIsolationOptions{}
	contextEng := &ContextEngineeringOptions{}
	newTestInvocation(t, ctx, cfg, false, args, func(cmd *cobra.Command, fl *flagSet) {
		isolation.register(cmd, fl)
		contextEng.register(cmd, fl)
	})
	return isolation, contextEng
}
