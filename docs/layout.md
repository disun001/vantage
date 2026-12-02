# Layout

```text
cmd/vantage/        CLI: main.go dispatches; one file per subcommand
                    (list.go, restore.go, capture.go, pick.go, renamepane.go, hook.go, hooks.go, project.go, tui.go); flags.go holds shared flag helpers
internal/workspace/ workspace schema, load, validate, config dir lookup
internal/tmux/      thin adapter over the tmux CLI (the only place that execs tmux)
internal/git/       thin adapter over the git CLI (the only place that execs git)
internal/project/   project schema, load, validate, projects dir, clone and status of main clones
internal/restore/   builds a live session from a Workspace
internal/manage/    create, rename, delete workspaces (file and live session together)
internal/capture/   reads a live session back into a Workspace (ps lookup for ssh/commands)
internal/askpass/   SSH_ASKPASS helper, its unlock server and prompt matching; answers only a plain password prompt
internal/vault/     age-encrypted ssh password store keyed by host alias; no ssh, no printing of secrets
internal/sshconfig/ list hosts (alias, address, user, port, jump) from ssh_config; guarded add and edit of Host blocks
internal/hostuse/  what depends on an ssh alias (workspaces, live panes) before it is deleted; closes the panes, strips saved ones
internal/chat/      chat status model (states, pane option value) and the Claude Code adapter: event mapping, settings.json hook install; no tmux
internal/connections/ which ssh hosts are already open in live tmux panes
internal/pick/      fuzzy menu (local or ssh) and the split it creates
internal/embed/     runs a program in a PTY and mirrors it in a virtual screen
internal/limits/    claude 5-hour and weekly usage: stream-json parser, the cheap `claude -p` probe, config.toml
internal/tui/       sidebar of sessions + embedded tmux client, focus keys
examples/tmux       tmux snippet binding prefix S / V to the picker
examples/workspaces sample definitions (the only workspace files tracked)
docs/               contributor docs
```

## Rules

- **Dependencies point inward.** `cmd` -> `restore`/`capture`/`pick`/`tui` -> `workspace`, `tmux`, `sshconfig`, `embed`, `chat`. `chat` imports nothing from this repo. `workspace` imports nothing from this repo. `tmux` imports nothing from this repo. `tui` -> `limits`; `cmd` -> `limits`. `limits` imports nothing from this repo. `project` -> `git`, `workspace` (config dir, workspace files for the project link); `git` imports nothing from this repo.
- **Only `internal/limits` runs `claude`.**.
- **Only `internal/git` runs `git`.** Same reasoning: one place to validate and to fake.
- **Only `internal/tmux` runs `tmux`.** Everything else calls its methods. This keeps the socket-safety rule in one place and makes mocking possible.
- **Business logic does not live in `cmd`.** Command files parse flags, call a package, and print.
- **New subcommand = one new file in `cmd/vantage/` + one entry in `commands` (`main.go`).**
- Code style rules (file size, errors, interfaces, tests) are in `go-conventions.md`.
- **Everything is under `internal/`.** There is no public Go API yet.
- New packages need a one-sentence package comment saying what they own.
