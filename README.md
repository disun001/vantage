# vantage

A terminal workspace manager built on tmux. Save your tmux sessions as small
text files, restore them with one command, and jump between sessions and ssh
hosts from a sidebar.

## Why

tmux keeps your terminal alive, but it forgets your layout after a reboot and
gives you no overview of what is open. Vantage adds:

- **Workspaces.** Windows, panes, directories and ssh hosts saved as one
  readable TOML file per workspace. Restore it with `vantage restore`, or save a
  running session with `vantage capture`.
- **A sidebar.** Every session and its windows in one tree, next to a real tmux
  client. Your tmux keys, panes and plugins keep working.
- **ssh awareness.** Your `~/.ssh/config` hosts in the sidebar. See which are
  connected, jump to an open pane, or open a new ssh split from a pop-up. Log in
  with a key or a password kept in an encrypted vault.
- **Projects.** A set of git repos cloned, kept fresh and shown with their
  state, linked to workspaces.

## Install

macOS and Linux (including WSL), with [Homebrew](https://brew.sh):

```sh
brew install disun001/tap/vantage
```

This also installs tmux. Other options (`go install`, prebuilt binaries, build
from source) are in [docs/installation.md](docs/installation.md).

## Quick start

```sh
mkdir -p ~/.config/vantage/workspaces
curl -o ~/.config/vantage/workspaces/demo.toml \
  https://raw.githubusercontent.com/disun001/vantage/main/examples/workspaces/demo.toml

vantage list              # demo
vantage restore demo      # creates the tmux session "demo"
tmux attach -t demo
```

Or run `vantage` on its own to open the sidebar. Press `n` to create a
workspace, `H` to see your ssh hosts, `P` for projects, `M-s` to switch focus between the
sidebar and tmux. The full key list is in [docs/usage.md](docs/usage.md).

To save a session you already have running:

```sh
vantage capture mysession
```

### Claude chat status

Run `vantage hooks install` once to see what each Claude Code chat is doing.
Every window in the sidebar shows a dot per chat in it: blue working, peach
waiting for you, green finished (until you look at that window), red error,
a dim ring idle. A folded session shows its chats' dots on its own line. It
adds hooks to `~/.claude/settings.json` (a copy is kept next to it as
`settings.json.vantage-bak`); `vantage hooks uninstall` removes them. Chats
over ssh are not shown yet.

## Safety

- Editing an ssh host in the TUI changes `~/.ssh/config`. Vantage keeps a backup
  (`config.vantage.bak`), writes atomically and refuses to write anything it
  cannot parse back. Details in [docs/usage.md](docs/usage.md#safety).
- Commands in a workspace never run on restore unless you set `autorun = true`.
- Stored ssh passwords sit in an age-encrypted vault, never in a command line or
  `~/.ssh/config`. See [docs/usage.md](docs/usage.md#key-and-password-login).
- Vantage runs `tmux`, `ps`, `ssh` and `git`. Network traffic comes only from those.

## Requirements

- tmux 3.2 or newer
- macOS, Linux, or Windows through WSL. Native Windows is not supported.

## Docs

| Doc                                                  | Read it for                                  |
| ---------------------------------------------------- | -------------------------------------------- |
| [docs/usage.md](docs/usage.md)                       | Commands, TUI keys, safety                   |
| [docs/installation.md](docs/installation.md)         | Install options, config location, tmux setup |
| [docs/projects.md](docs/projects.md)                 | Projects: repos, clone, status               |
| [docs/workspace-format.md](docs/workspace-format.md) | TOML schema reference                        |
| [docs/architecture.md](docs/architecture.md)         | Design decisions and their reasons           |

## Project status

Vantage is a personal project. I build it for my own workflow, so the roadmap
is mine: there is no public roadmap, and feature requests may not be accepted.
It is shared as is, with support on a best-effort basis. If it fits how you
work, great. If it does not, forks are welcome under the MIT license.

## Contributing

Bug reports and ideas are welcome as issues. For anything bigger than a small
fix, please open an issue first so we can agree on the approach before you write
code. See [docs/contributing.md](docs/contributing.md). Report security
problems privately, as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
