# lazyp4

A terminal UI for [Perforce P4](https://www.perforce.com/products/helix-core), inspired by [lazygit](https://github.com/jesseduffield/lazygit).

![Screenshot](.github/Screenshot.png)

## Requirements

- `p4` CLI installed and in `$PATH`
- A configured Perforce workspace (`P4PORT`, `P4USER`, `P4CLIENT`, a P4CONFIG file, or the lazyp4 config file)
- Go 1.26+ when installing with Go or building from source

## Installation

On Windows, once the package is available in WinGet:

```powershell
winget install --exact --id Solessfir.lazyp4
```

On Linux, install the latest release with:

```bash
curl -fsSL https://raw.githubusercontent.com/Solessfir/lazyp4/main/install.sh | sh
```

To choose another directory, run the downloaded script as `sh install.sh /your/bin`.

Or install with Go:

```bash
go install github.com/solessfir/lazyp4/cmd/lazyp4@latest
```

The executable is installed in `GOBIN`, or `GOPATH/bin` when `GOBIN` is unset. Add that directory to `PATH`.

Download the release archive for your OS and architecture from [GitHub Releases](https://github.com/Solessfir/lazyp4/releases). Extract `lazyp4` (`lazyp4.exe` on Windows) and place it in a directory on `PATH`.

Or build the current `main` branch from source:

```bash
git clone https://github.com/solessfir/lazyp4
cd lazyp4
go build -o lazyp4 ./cmd/lazyp4
```

## Configuration

Connection settings are resolved in this order (highest priority first):

1. **P4CONFIG files** - native Perforce lookup includes ancestor inheritance and uses the first occurrence of duplicate settings
2. **Native Perforce settings** - effective `P4PORT`, `P4USER`, and `P4CLIENT` from `p4 set`, including environment variables, P4ENVIRO, and platform registry settings
3. **lazyp4.toml** - platform config file (lowest priority)

With `env_over_toml = false`, explicit TOML values take precedence over native settings outside P4CONFIG; native settings still fill empty fields. P4CONFIG always takes priority.

Config file location:

| Platform | Path |
|----------|------|
| Linux    | `~/.config/lazyp4/lazyp4.toml` |
| macOS    | `~/Library/Application Support/lazyp4/lazyp4.toml` |
| Windows  | `<lazyp4.exe directory>/lazyp4.toml` |

All fields are optional:

```toml
[p4]
port         = "ssl:your-server:1666"  # Perforce server address
user         = "youruser"              # Perforce username
client       = "your-workspace"        # Workspace (client) name
env_over_toml = true                   # Native settings win over TOML; P4CONFIG always wins

[auth]
store_password = false           # Opt in to password reads/writes in the system keyring

[ui]
fetch_interval    = "10m"        # Background refresh interval (empty = disabled)
pending_tree_view = true         # Start pending pane in tree view (false = flat list)
nerd_font_icons   = false        # Show file and folder icons (requires a Nerd Fonts v3 font)
pending_position  = "left"       # "left": in the side column; "right": above the main view, wide and tall for long file lists
history_author    = "user"       # Who History names per change: "user" or "workspace" (for teams sharing one account)

[theme]                          # Optional. Values are "#rrggbb" or an ANSI index 0-255; empty keeps the default
accent    = ""                   # Focused borders, keys (default 4)
secondary = ""                   # Changelist and shelf headers (default 12)
border    = ""                   # Unfocused borders (default #44464f)
cursor_bg = ""                   # Selected row background (default #292a2e)
add       = ""                   # Adds, diff additions (default 2)
edit      = ""                   # Edits with changes (default 3)
delete    = ""                   # Deletes, diff removals (default 1)
conflict  = ""                   # Unresolved files (default 9)
info      = ""                   # Diff hunks, activity, help keys (default 6)
marked    = ""                   # Files marked for submit (default 10)
filter    = ""                   # Filter bar (default 11)

[linux]
file_manager = ""                # File manager for `O` key (e.g. "nemo"). Auto-detected if empty.
```

### Themes and matugen

ANSI index colors follow your terminal's palette, so a themed terminal already recolors most of lazyp4. A `theme.toml` next to `lazyp4.toml` overrides `[theme]`, which lets a generator such as [matugen](https://github.com/InioX/matugen) write colors without touching your hand-written config. Only its `[theme]` section is read.

`~/.config/matugen/templates/lazyp4-theme.toml`:

```toml
[theme]
accent    = "{{colors.primary.default.hex}}"
secondary = "{{colors.tertiary.default.hex}}"
border    = "{{colors.outline_variant.default.hex}}"
cursor_bg = "{{colors.secondary_container.default.hex}}"
conflict  = "{{colors.error.default.hex}}"
```

`~/.config/matugen/config.toml`:

```toml
[templates.lazyp4]
input_path = '~/.config/matugen/templates/lazyp4-theme.toml'
output_path = '~/.config/lazyp4/theme.toml'
```

The theme is read at startup, so restart lazyp4 after changing the wallpaper.

Password storage is disabled by default. When enabled, credentials are stored separately for each effective server and user. Existing Perforce login tickets work with either setting.

lazyp4 verifies the connection before requesting a password and never accepts an unknown SSL fingerprint automatically. Verify the fingerprint with your Perforce administrator, then register it with `p4 -p ssl:your-server:1666 trust -i <verified-fingerprint>` before launching lazyp4.

## Layout

Like lazygit, every list sits in the left column: Status, `[1]` Browser, `[2]` Pending, `[3]` Streams, `[4]` Shelved and `[5]` History. Each pane is sized to its content, the focused one grows to show all of its rows, and spare rows go to the Browser. The right side is the main view, which always shows the selection: a pending file's diff, a browsed file's diff or preview, or the description and diff of a History change or a shelf. Binary files, which no diff can show, get their type, size, have and head revisions, last change, lock and who else has them open. Click Status to see server and workspace details there: address, version, uptime, license, user, root and host. The command log sits under the main view.

In a wide History pane (half or full screen with `+`), each change shows its date and the full name of who submitted it. Set `history_author = "workspace"` to show workspace names instead of user names.

With `pending_position = "right"`, Pending moves to the top of the right column at full width and two thirds of the height, with the main view below it, for workspaces with long lists of binary assets.

## Keybindings

Press `?` inside the app for context-sensitive help. Keys follow lazygit where the actions match: `c` submits, `s` shelves, `e` edits, `o` opens, `d` discards, `p` syncs and `z` undoes.

Type to fuzzy-search descriptions, or start with `@` to search keys. Use arrow keys, Page Up/Down, Home, and End to scroll. Escape clears a filter first, then closes help; Ctrl+C closes it immediately, and Enter runs the highlighted binding.

### Global

| Key | Action |
|-----|--------|
| `j` / `k` | Navigate down / up |
| `Tab` | Cycle pane focus |
| `1` - `5` | Jump to pane by number |
| `0` | Focus the main view |
| `+` / `_` | Grow / shrink the focused pane: a third of the width, half, or full screen |
| `@` | Show / hide the command log |
| `Esc` | Back to browser pane |
| `g` | Filter History to the selected file or folder; again to show the whole stream |
| `f` | Fetch - count mapped CLs newer than the highest have CL |
| `p` | Sync selected path (browser pane) or entire workspace (other panes), then safely auto-merge (`-as`) and open the conflicts pane for anything left |
| `z` | Undo the last revert, discard or move. Reverted content is kept in a hidden shelf until undone or until lazyp4 quits. If a file is open again, changed on disk or locked by someone else, nothing is overwritten and the shelf appears in Shelved |
| `r` | Refresh |
| `X` | Cancel current operation |
| `v` | Visual mode (disables mouse for text selection) |
| `?` / `x` | Keybindings help and action menu - `Enter` runs the highlighted binding |
| `q` | Quit |

### Browser pane

| Key | Action |
|-----|--------|
| `Enter` / `l` | Expand directory |
| `h` | Collapse directory |
| `b` | Switch between Workspace files (on your disk) and Depot files (on the server, including ones you have not synced) |
| `t` | Toggle tree / flat view |
| `/` | Filter / search |
| `Space` | File: add it to Pending or take it out again (see below). Folder: reconcile (edit / add / delete) |
| `a` | Reconcile the whole folder the selection is in |
| `E` | Checkout for edit - works on files and folders (recursive) |
| `e` | Edit in `$VISUAL` / `$EDITOR` |
| `d` | Discard (revert) checked-out file |
| `u` | Revert unchanged files only (skips files with local changes) |
| `o` | Open with the default app |
| `O` | Reveal in file manager |
| `P` | Force sync selected file or folder |
| `D` | Mark for delete |

`Space` works like staging in lazygit. An untouched file is checked out, and one that is changed, new or deleted on disk is reconciled. On an open file it reverts an unchanged edit, keeps the file on disk for an add, and restores a deleted file. If the file has local changes, it asks whether to keep them on disk (`p4 revert -k`) or discard them. Merged, moved and unresolved files are left alone, since closing them would lose that record - discard them with `d`.

### Pending pane

| Key | Action |
|-----|--------|
| `Space` | Mark / unmark file for partial submit |
| `a` | Mark / unmark every file in the changelist |
| `e` | Edit in `$VISUAL` / `$EDITOR` |
| `o` / `Enter` | Open with the default app |
| `O` | Reveal in file manager |
| `l` / `h` | Expand / collapse folder |
| `c` | Submit - opens a summary and optional description (`Tab` switches field, `Ctrl+S` submits); uses marked files if any. Files without changes are closed instead of submitted |
| `s` / `S` | Shelve selected or marked files into a new CL, with revert / without revert |
| `m` | Move file(s) to a different CL |
| `d` | Discard selected file, marked files, or CL files; skips confirmation if a single file is unchanged; `dd` also deletes local added files |
| `u` | Revert unchanged files only - works on selected file, marked files, or entire CL |
| `R` | Show conflicts (scoped to file or folder) |
| `t` | Toggle tree / flat view |
| `/` | Filter / search |

Each pending file shows a status letter: `M` edit, `A` add, `D` delete, `R` move, `I` integrate or branch, `U` needs resolve.

In discard confirmation, use `j` / `k` or arrow keys to choose, `Enter` to execute, and `Esc` to cancel. `x` reverts the confirmed files; `d` also deletes local files opened for add when that option is available.

### Streams pane

| Key | Action |
|-----|--------|
| `Space` / `Enter` / `l` | Switch workspace to selected stream. With files open, choose to shelve them (restored on switching back) or carry them over with `r`. Untracked files are never opened for add |
| `i` | Integrate - pull from parent (`m`) or push to parent (`c`) |

Pull selects a child stream and merges its parent into the current child workspace. Promotion selects the source child while using a workspace for its parent, then stages a copy from child to parent. The app checks the workspace direction before running either operation.

### Shelved pane

| Key | Action |
|-----|--------|
| `u` | Unshelve + delete shelf |
| `d` | Delete shelf |

Unshelve deletes the shelf only after every shelved file is confirmed restored. Failed or partial unshelves retain the complete shelf. Cross-stream unshelves using `-S` retain the source shelf because remapped file identities cannot be verified automatically.

### Conflicts pane

| Key | Action |
|-----|--------|
| `Enter` | Interactive `p4 resolve` for the selected conflict, honoring effective `P4MERGE` |
| `a` | Automatic merge (`-am`) of displayed scoped conflicts |
| `t` | Accept theirs (`-at`), after confirmation |
| `y` | Accept yours (`-ay`), after confirmation |
| `s` | Safe automatic resolve (`-as`) of displayed scoped conflicts |
| `Esc` | Close conflicts pane |

### History pane

| Key | Action |
|-----|--------|
| `Space` / `Enter` | Checkout workspace to selected CL |

## Development

```bash
go test ./...
go vet ./...
```

Native configuration tests run when `p4` is in PATH. Set `LAZYP4_TEST_P4D` to a `p4d` executable to also run server integration tests against temporary loopback servers and workspaces.

## License

Licensed under the [MIT License](LICENSE).
