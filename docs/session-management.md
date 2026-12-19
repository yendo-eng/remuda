# Session Management

Remuda has concepts of **workspaces** and **sessions**:

- A workspace is a checkout of a git repo, either as a worktree or as a separate clone.
- A session is an active agent instance running inside of a terminal multiplexer.

By default, a session is launched in a workspace located at
`~/.remuda/repos/<org>/<repo>/<session-name>`.

Remuda supports these terminal multiplexers:

- tmux (default)
- zellij
- herdr-tui
- rex (see [Rex](#rex))
- herdr-core (see [herdr-core](#herdr-core))

Sessions are looked up in every multiplexer: all of them are shown by
`session list`, and any of them can be passed by name to the other session
commands. New sessions are created in the multiplexer chosen with
`--session-manager` (`REMUDA_SESSION_MANAGER`, or `session.manager` in
config). Creating a session fails if a session in any multiplexer already has
its name.

Multiplexers that aren't installed are skipped, as are `herdr-tui` with no
Herdr server running and `herdr-core` with no core running. With any other
error from a multiplexer, the command fails.

Some commands support a `--pick` flag which requires `fzf` to be installed.

## Examples

```bash
# List active Remuda sessions (filtered by naming convention)
remuda session list

# Emit JSON instead of plain text
remuda session list --json

# Attach to a session by name or pick interactively
remuda session attach acme-org/example-repo/feature-login-audit
remuda session attach --pick

# Print recent pane output (like tail -n)
remuda session readbuf acme-org/example-repo/feature-login-audit -n 500
remuda session readbuf --pick -n 200
# Print the full pane history
remuda session readbuf acme-org/example-repo/feature-login-audit -n 0

# Send a prompt to one or more sessions (use --pick to multi-select)
remuda session send acme-org/example-repo/feature-login-audit "Summarize what you've done so far"
remuda session send --pick "Continue with the next step"
remuda session send --name acme-org/example-repo/feature-login-audit --name acme-org/example-repo/feature-cache-indexing "Sync up on next steps"
remuda session send --no-newline acme-org/example-repo/feature-login-audit "export DEBUG=1"

# Kill one or multiple sessions
remuda session kill --name acme-org/example-repo/feature-login-audit
remuda session kill --pick                # multi-select via fzf
# optionally also remove the associated workspace
remuda session kill --cleanup --name acme-org/example-repo/feature-login-audit
# optionally close the associated PR, if there is one
remuda session kill --close-pr --name acme-org/example-repo/feature-login-audit
# optionally close the PR with a closing comment
remuda session kill --close-pr="closing this PR from remuda" --name acme-org/example-repo/feature-login-audit
# optionally close the beads issue associated with the session branch
remuda session kill --close-bd --name acme-org/example-repo/feature-login-audit
# merge the associated PR before killing the session
remuda session kill --merge --name acme-org/example-repo/feature-login-audit
# override merge flags for this run (replaces config defaults)
remuda session kill --merge --merge-flag=--squash --merge-flag=--delete-branch --name acme-org/example-repo/feature-login-audit

# List all Remuda-managed workspaces (active + inactive)
remuda workspaces list

# List active workspaces (with active sessions); one path per line for scripting
remuda workspaces list --active

# List inactive workspaces (no active session); one path per line for scripting
remuda workspaces list --inactive

# Open a workspace (active or inactive) in your preferred editor
remuda workspaces edit acme-org/example-repo/feature-login-audit

# Resume the most recent session in an inactive workspace
remuda session resume ~/.remuda/repos/acme-org/example-repo/feature-login-audit
remuda session resume --pick
remuda session resume --yolo ~/.remuda/repos/acme-org/example-repo/feature-login-audit
remuda session resume --agent claude --model claude-sonnet-4-6 ~/.remuda/repos/acme-org/example-repo/feature-login-audit "Continue from the last checkpoint and add tests"
remuda session resume --agent-cmd "codex resume --last" ~/.remuda/repos/acme-org/example-repo/feature-login-audit "Continue"

# Reap active sessions older than a threshold (dry-run by default)
remuda session reap --older-than 336h
remuda session reap --older-than 336h --dry-run=false
# optionally also remove the associated workspace
remuda session reap --older-than 336h --dry-run=false --cleanup
# interactively pick from eligible sessions
remuda session reap --older-than 336h --pick
```

`remuda workspaces list`, `remuda workspaces list --active`, and
`remuda workspaces list --inactive` all respect `workspaces.ignore` patterns
from config. `--active` and `--inactive` are mutually exclusive.

`remuda session resume` supports the same post-clone launch flags as `remuda vibe`:

- `--agent`, `--model`, `--reasoning-level`, `--agent-cmd`
- `--use`, `--no-use`, `--use-position`, `--jira`, `--github-issue` (alias: `--gh-issue`)
- `--openai-api-key`
- `--profile`, `--yolo`, `--[no-]detached`, `--attach`, and isolation flags
- an optional trailing prompt argument

The first `vibe` launch in a workspace writes its settings to a local
`.remuda.json` manifest. It records the agent, model, reasoning level, yolo
setting, custom agent command and arguments, saved prompt selection and
position, and isolation settings, including the runtime. Inherited isolation
environment variable names are recorded, but their values are not. The
manifest is excluded through the workspace's local Git exclude file, so it
does not appear in `git status` or get committed.

Manifests written with an older schema version cannot be resumed. Delete
`.remuda.json` to resume with config defaults.

Resume settings resolve in this order: typed flags, environment variables,
the selected profile, the manifest, per-repo defaults, then base config.
Profiles selected through `--profile`, `REMUDA_PROFILE`, or
`per_repo.<slug>.profile` override manifest values field by field. If the
selection names a profile pool and the workspace has a manifest, the pool is
not rolled or applied again; the manifest already records the concrete settings
used when the workspace was launched. Without a manifest, the pool is resolved
once after the workspace is selected.

Workspaces without a manifest use the defaults below.

Default behavior:

- Codex is used by default (`codex resume --last`).
- If `REMUDA_AGENT=claude` or profile/config defaults resolve to `claude`,
  Remuda resumes with `claude --continue` (directory-scoped latest conversation).
- Remuda intentionally does not use `claude --resume` because that command opens
  an interactive picker.
- If `REMUDA_AGENT=copilot` or profile/config defaults resolve to `copilot`,
  Remuda resumes with `copilot --continue`, which reopens the latest
  Copilot session recorded for the workspace directory, so its transcript keeps
  growing in the same host `~/.copilot/session-state/<session-id>/`. Opening one
  Copilot session from two processes at once is undefined, so do not open a
  worker's session on the host while its container is running.
- If `REMUDA_AGENT=agy` or profile/config defaults resolve to `agy`, Remuda
  resumes with `agy --continue`, which reopens the most recent agy conversation
  for the workspace.
- If `REMUDA_AGENT=opencode` or profile/config defaults resolve to `opencode`,
  Remuda resumes with `opencode --continue` for host sessions. OpenCode sessions
  launched with container isolation cannot be resumed yet; resume them on the
  host.
- An agent that resolves to `bash` fails with a "resume unsupported" error.
  Pass `--agent codex`, `claude`, `opencode`, `copilot` or `agy`, or a custom
  `--agent-cmd`.

Clone-creation flags are not available on `session resume`:
`--repo`, `--repo-url`, `--full-clone`, `--no-clone-hooks`, and wizard repo
selection remain `vibe`/`clone` concerns.

For `session kill --merge`, merge flags are selected with this precedence:

1. CLI `--merge-flag` values (repeatable; replaces config list)
2. `defaults.merge.gh_flags` in config
3. built-in default `--rebase`

## Session List JSON

`remuda session list --json` prints an array with an object per session. Along
with `Name`, `Attached`, `CreatedAt` and `Multiplexer`, each object has:

- `AgentStatus`: what the agent in the session is doing: `working`, `idle`,
  `done`, `blocked` (waiting on a person, such as at a permission prompt) or
  `error`. Empty when unknown.
- `Address`: the session manager's own address for the session. Empty when
  unknown.

Only herdr-core, herdr-tui and rex sessions have them:

- herdr-core: `AgentStatus` is the status the agent reports to hc, and
  `Address` is the address of the session's terminal, as `hc attach` takes it.
- herdr-tui: `AgentStatus` is the agent status of the session's workspace, and
  `Address` is the workspace's ID, as `herdr workspace focus` takes it.
- rex: `AgentStatus` is the status the agent reports to Rex with OSC 7501 in
  the session's `agent` block, and `Address` is the session's ID, as `rex -s`
  takes it.

`session list` fails on a status that Remuda doesn't recognize, unless the
session is in rex. An unrecognized rex status is reported as `idle`, per Rex's
API schema.

## Resume Ignore Patterns

`remuda session resume --pick` skips any workspace matching `session.prune.ignore`
in the config file, so those workspaces are not offered as candidates. Patterns
match `org/repo/workspace` relative to the repos base dir, using Go `path.Match`
rules (`*` and `?` do not cross `/` boundaries).

Example:

```yaml
session:
  prune:
    ignore:
      - "acme-org/example-repo/keep-*"
      - "*/utils/archive-*"
```

## Rex

[Rex](https://www.superlogical.com/rex) is Superlogical's terminal emulator and multiplexer. 
To create new sessions in Rex:

```bash
remuda --session-manager rex vibe --name feature/pagination "Implement pagination for transactions"
```

```yaml
session:
  manager: rex
```

- The `rex` CLI is looked up in `$REX_BIN_DIR`, then on `PATH`, then at the
  Rex app's install location,
  `~/Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex`.
- Rex Server is never started by Remuda, so open the Rex app first. The API
  revision shown by `rex version` must be 7 or later.
- Sessions are labeled `org/repo/workspace`. Duplicate labels are allowed in
  Rex, so a name shared by more than one live Rex session is rejected rather
  than guessed at; kill the extra session in Rex.
- Rex has no terminal attach. With `session attach`, the Rex app is brought
  forward and the session is selected in it. This needs the app running, with
  Remote Control turned on in its settings under Rex Server; otherwise attach
  fails with Rex's error.
- When an agent exits, its Rex session is kept with no windows. Such sessions
  are hidden from `session list`. They are removed by `session kill` of their
  name, along with the live session of that name. For a name that only has
  empty sessions, `session kill` fails with "session not found"; close those
  sessions in Rex instead.
- The agent status in `session list --json` is empty when the session's
  `agent` block is closed, or when another block is also labeled `agent`.

## herdr-core

herdr-core is Herdr's terminal runtime. Its CLI is `hc`, and the Herdr desktop
app is one of its clients. It is a separate product from the Herdr TUI behind
the `herdr-tui` session manager, and the two don't share sessions. To create
new sessions in herdr-core:

```bash
remuda --session-manager herdr-core vibe --name feature/pagination "Implement pagination for transactions"
```

```yaml
session:
  manager: herdr-core
```

- Remuda connects to the socket `hc` would use: `HC_SOCKET`, else `socket` in
  `$XDG_CONFIG_HOME/herdr-core/config.toml` (`~/.config/herdr-core/config.toml`
  by default), else `$XDG_STATE_HOME/herdr-core/<session>/<session>.sock`,
  where `<session>` is `HC_SESSION` or `default`. With defaults, that is
  `~/.local/state/herdr-core/default/default.sock`.
- A core is never started by Remuda, so start one first; any `hc` command,
  such as `hc ls`, starts one. With no core running, herdr-core is skipped
  when sessions are looked up, and creating a session in it fails with
  "herdr-core is not running". The core must speak protocol generation 1;
  with a core that speaks another, commands fail.
- Each session is an hc terminal labeled `remuda.session=org/repo/workspace`.
  A name shared by more than one live terminal is rejected rather than
  guessed at; end the extra terminal with `hc`.
- Sessions have no parent terminal, so they don't end with the hc terminal
  Remuda was run from.
- `session attach` runs `hc attach` on the session's terminal, with
  `HC_SOCKET` set to the socket above. `hc` is looked up on `PATH`, then at
  `~/.local/bin/hc`.
- While a full-screen agent is working, `session readbuf` prints only its
  screen; read again once it stops.
- `session send --no-newline` isn't supported, since Enter is pressed after
  every send. A send to an agent that is blocked, such as on a permission
  prompt, fails with herdr-core's reason.
- Codex runs with `--no-daemon` in herdr-core sessions; without it, Codex's
  commands run outside hc.
- Finished terminals are hidden from `session list`. They are removed by
  `session kill` of their name, along with the live terminal of that name.
  For a name that only has finished terminals, `session kill` fails with
  "session not found"; remove those with `hc` instead.
- Each session appears in the Herdr desktop app in a space of its own,
  named after the workspace folder. The space is set by the label
  `herdr.space=remuda/org/repo/workspace` on the session's terminal.
  Sessions started while the app is closed appear when it's opened, and a
  session's space is removed along with its terminal by `session kill`.

## Shell Completions

Remuda generates shell completion scripts via cobra.

- Generate a script: `remuda completions <bash|zsh|fish|powershell>`
- Load it from your shell profile, e.g. `source <(remuda completions bash)` or `remuda completions fish | source`.
