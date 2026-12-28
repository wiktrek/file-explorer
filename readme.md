# TFE · Terminal File Explorer

Browse directories in tabs, search names or file contents, preview files, and edit text in your terminal. Press **?** for searchable shortcuts.

## Install

Install Go 1.24.2 or newer and run the installer from the repository. Both installers build TFE for your user account. After installation, run `tfe update` from any directory to install the latest stable tag from GitHub.

**Linux and macOS**

```sh
./install.sh
```

This installs `~/.local/bin/tfe`. If the directory is missing from PATH, the script updates your Bash, Zsh or Fish configuration, falling back to `~/.profile` for other shells. Follow the printed instructions for your current terminal.

**Windows PowerShell**

```powershell
.\install.ps1
```

This installs `tfe.exe` in `%LOCALAPPDATA%\Programs\TFE` and adds that directory to your user PATH and current PowerShell session.

Run `tfe` from any directory or pass a folder with `tfe ~/Downloads`.

On Linux and macOS, `make install PREFIX=/your/prefix` is also available for custom destinations. The default prefix is `~/.local`.

On Linux and macOS, run `make uninstall` from the repository to remove the installed binary. If you used a custom prefix, use the same one with `make uninstall PREFIX=/your/prefix`. Your settings and bookmarks are preserved.

```text
tfe [options] [directory]
tfe open [directory]
tfe help
tfe version
tfe restore
tfe update --check
tfe update
tfe update --force
tfe rollback
tfe doctor
tfe config
tfe history
tfe clean [--yes]
tfe completion bash|zsh|fish
tfe --restore
tfe --help
tfe --version
tfe --cwd-file FILE [directory]
```

Run `tfe update --check` to compare the installed Git revision with the highest stable [GitHub tag](https://github.com/wiktrek/file-explorer/tags). Both lightweight and annotated tags such as `v1.10.0` or `1.10.0` work. Versions sort numerically. Untagged commits, prereleases and non-version tags are ignored. Without a stable tag, even `--force` leaves the installation unchanged. When the revisions differ, `tfe update` clones the selected tag into a temporary directory, builds it with Go and replaces the running executable for the next launch. Git, Go and write access to the install directory are required. The updater leaves your working tree and settings alone. A matching revision skips the build, including for local builds with uncommitted changes. Rerun the installer to install local edits.

TFE warns about locally modified builds and requires `tfe update --force` to replace them or switch from a newer or unrelated revision. Force also rebuilds a matching revision. Git commands time out after 45 seconds and builds after five minutes. Each successful update keeps the prior executable beside TFE with a `.previous` suffix. Run `tfe rollback` to swap the two builds.

Run `tfe doctor` to check Git, Go, configuration files and directory permissions. Use `tfe config` to open the user configuration with `VISUAL` or `EDITOR`. Run `tfe history` to list recorded folder counts. Running `tfe clean` asks before clearing folder counts and undo records. Use `--yes` for unattended cleanup. Bookmarks, settings and the saved workspace are preserved. Preview caches live in memory and disappear at exit.

### Shell completion

Add the line for your shell to its startup file. In Zsh, load it after `compinit`.

```sh
# Bash
source <(tfe completion bash)
# Zsh
source <(tfe completion zsh)
# Fish
tfe completion fish | source
```

Command names are reserved. Use `tfe ./help` or `tfe open help` to browse a directory named `help`.

A directory argument overrides DefaultPath. For Bash or Zsh, run `source ./shell.sh` from this checkout and use `tfecd` to change your shell's directory on exit. To keep the function, source the script by absolute path in your shell startup file. Plain `tfe` leaves your shell in place.

On normal exit TFE saves tab directories, selections, active tab, dual panes and preview settings in `session.json` beside your user bookmarks. Run `tfe --restore` to resume. Missing directories are skipped. An explicit directory takes precedence over restoration.

Click a row to select it, double-click to open it and scroll with the wheel. Click the inactive pane to focus it. Large folders show a first page of up to 512 entries and add progressively larger sorted batches as they load. Select all becomes available when loading finishes.

TFE watches both open panes for changes in their immediate directories and keeps the selected name when possible. Refresh waits for dialogs, editing, operations and recursive searches to finish. TFE also watches the active repository for index changes such as staging and unstaging. Inactive tabs reload when you select them.

## Shortcuts

| Keys | Action |
| --- | --- |
| T | Preview themes with arrows or j/k. Enter saves the choice to your user config, Esc restores the previous colors. |
| `:` | Search commands by category, key or description. Tab / Shift+Tab jump between categories. Use arrows to select and Enter to run. |
| `\|` / Ctrl+W | Toggle dual panes / switch focus. Use `y` or `m`, switch panes, then `p` to copy or move. |
| z | Toggle Git diff preview against HEAD for the selected file or folder. Includes staged and unstaged changes together, excludes untracked files. |
| ? | Search categories, keys or descriptions. Tab / Shift+Tab jump between matching categories. Arrows and Page Up / Page Down scroll. Esc closes help. |
| Alt+Left / Alt+Right | Go back / forward |
| B / b | Toggle a persistent bookmark / choose a bookmark |
| t / w | Duplicate the current directory in a tab / close tab |
| Tab / Shift+Tab | Next / previous tab. Each tab remembers its directory, cursor and navigation history. |
| Z | Search folders by path, most opened first. Each row shows the open count. Ties sort by path. Enter opens the selection. |
| J | Jump to an absolute, relative or ~/ path. Use arrows and Tab to complete directories. |
| F | Search file contents with ripgrep (`rg`), using smart-case regexes |
| v / [ / ] | Toggle preview / shrink or grow the file list |
| i / I | Toggle size and date columns / Git ignore rules |
| P | Inspect properties and edit octal permissions, e.g. 644. OS restrictions apply. |
| R | Preview a bulk rename on marked files. Enter applies it. |
| a | Browse ZIP, tar, tar.gz or tgz. Type to filter. Enter extracts all, Ctrl+X extracts the highlighted entry. |
| X | Cancel the running operation |
| u | Undo the most recent supported operation. Repeat to go further back. |
| U | Forget the newest undo entry after confirmation. Files stay in place. |
| ! | Start a shell in the selected directory or current folder. Run `exit` to return. |
| V | Show a full image with Kitty's kitten icat, iTerm2's imgcat or chafa. Press Enter to return. |
| `↑`/`k`, `↓`/`j`, `pgup`, `pgdown`, `g`, `G` | move |
| `enter` | open folder / open text in `$EDITOR`, other files with their default app |
| `esc`/`backspace`/`h` | clear search or go up (`esc` clears marks first) |
| `e` | edit file in the built-in editor (`ctrl+s` save, `esc` close) |
| `o` | open in `$EDITOR` |
| `O` | open with the default app |
| `/` | search this folder |
| `ctrl+f` | search this folder and all subfolders |
| `n`/`ctrl+n` | new file, end the name with `/` for a folder |
| `r`/`f2` | rename |
| `space` | mark / unmark |
| `ctrl+a` | mark / unmark everything shown |
| `d`/`delete` | move to trash |
| `D`/`shift+delete` | delete permanently |
| `y`/`ctrl+c` | copy |
| `m`/`ctrl+x` | cut |
| `p`/`ctrl+v` | paste |
| `c` | copy path |
| `s` | sort by name → size → modified |
| `S` | reverse the sort |
| `.` | show/hide hidden files |
| `q`/`ctrl+q` | quit |

The built-in editor accepts files up to 2 MB and 9,000 lines. Tabs display as four spaces. It tracks indentation and line endings per line and preserves tabs in unchanged portions of edited lines. It warns before overwriting external changes.

Copy, cut and delete work on the marked files, or the one under the cursor when nothing is marked.
Name searches match letters in order, so `dvw` finds `default_view.go`. Recursive results are limited to 500. The status line shows item count, selected file sizes (excluding directory contents) and available disk space. Git status uses two columns. The first shows staged changes and the second shows working tree changes. Untracked files show `??`.

The theme picker updates code, Markdown, folder and Git diff previews live. Image thumbnails retain their original colors. PNG, GIF and JPEG files up to 16 megapixels get true-color block thumbnails. Dual panes replace the preview. Press `v` or `z` to return to a preview. Below 60 columns only the focused list is visible.

## File operations

- For bulk rename, type `old=>new` to replace text, or `{n}-{name}` to number files in path order. Review the proposed names before pressing Enter. Duplicate or occupied destinations are rejected.
- On a paste conflict use **o** to overwrite, **s** to skip or **r** to generate a free name. Uppercase applies to all remaining conflicts. Esc cancels the plan. Overwrite keeps the old destination beside the new one with a `.tfe-backup` suffix. Remove backups manually when you no longer need them.
- Copies report bytes transferred without scanning the source tree first. Moves across filesystems compare file contents and link targets before deleting the source. Only verified entries are removed. A new child left in the source prevents removal of its parent. If verification or cleanup fails, inspect both paths before retrying.
- TFE saves up to 50 undo batches and directory visit counts in `history.json` beside your bookmarks. Sessions merge changes under a file lock every 15 seconds when no operation or panel is active, and on normal exit. This file contains local paths. The frequent folder picker skips missing folders and follows folder moves and renames made inside TFE.
- Undo checks the recorded paths, identities, permissions, sizes and modification times throughout the tree. Changes that preserve all these properties can go undetected. If a changed item blocks undo, use `U` to forget that batch. Undo covers creation, rename, copy, move, extraction and permission changes. Undoing creation, copy or extraction moves the result to the system trash. Linux and other freedesktop systems also support undoing trash. On Windows or macOS restore from the Recycle Bin or Trash. Permanent deletion and editor saves have no file-operation undo.
- Press `X` to cancel undo verification between entries. Cancellation stops copying and extraction during streaming. Deletion and system trash operations stop between selected items. Completed items remain in place.
- Archives extract to a fresh sibling directory. The extraction budget uses the smaller of the configured byte limit and reported available space. Failed extractions remove partial output. Links, special files and paths outside the destination are rejected. Extracted files are private and non-executable.

## Configuration

TFE reads `config.json` in the launch directory first, then the user configuration if no local file exists. User config lives in `~/.config/tfe/config.json` on Linux, `~/Library/Application Support/tfe/config.json` on macOS and `%AppData%\tfe\config.json` on Windows. Bookmarks live in `bookmarks.json` alongside the user config.

See [config.example.json](./config.example.json). Only your user config can define key bindings and commands.

| Setting | Default | Meaning |
| --- | --- | --- |
| DefaultPath | current directory | Initial folder |
| HidePath | false | Hide the header path |
| Keybinds | true | Show the shortcut footer |
| ShowHidden | true | Include hidden entries |
| Theme | harbor | `harbor` (blue), `fern` (green), `clay` (terracotta), and `iris` (violet) adapt to light and dark terminals. Choose `terminal` for ANSI colors, `mono` for monochrome UI, or a custom accent like `#89b4fa` or `6`. |
| MaxExtractBytes | 4294967296 | Maximum total extracted bytes per operation (4 GiB) |
| MaxExtractEntries | 100000 | Maximum entries per listing or extraction |
| Git | true | Display Git status when Git is installed |
| Ignore | false | Use Git to hide ignored paths in repositories. Controls ripgrep ignore handling too. |
| Columns | false | Include sizes and modification dates when space allows |
| Bindings | {} | Map a normal-mode key to another key, e.g. `{"ctrl+t":"t"}` |
| Commands | {} | Map a normal-mode key to an executable and argument array. Arguments support `{path}` and `{dir}`. |

Commands run in the current folder without shell expansion. Choose interactive programs or pagers to keep their output visible until you exit.

## Project layout

- `main.go` starts the CLI and passes in the build version.
- `internal/app` handles Bubble Tea state, key and mouse events, views, navigation and operation scheduling.
- `internal/filesystem` copies, moves and verifies files and directory trees.
- `internal/operations` captures and validates undo records.
- `internal/archive` reads ZIP and TAR archives and enforces extraction budgets.
- `internal/editor` preserves whitespace and line endings.
- `internal/preview` handles bounded text reads and binary detection.
- `internal/config` reads settings and user-defined commands.
- `internal/platform` handles OS-specific disk space, hidden files and cross-device errors.
- `internal/icons` maps file and folder names to icons.
- `internal/display` formats file sizes for both the UI and disk space reports.

Run `make test` or `go test ./...` from the repository root to test all packages.
