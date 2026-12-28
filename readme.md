# TFE · Terminal File Explorer

Browse directories in tabs, search names or file contents, preview files, and edit text in your terminal. Press **?** for searchable shortcuts.

## Install

Install Go 1.24.2 or newer and run the installer from the repository. Both installers build TFE for your user account. Run the same command again to update it.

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
tfe --restore
tfe --help
tfe --version
tfe --cwd-file FILE [directory]
```

A directory argument overrides DefaultPath. For Bash or Zsh, run `source ./shell.sh` from this checkout and use `tfecd` to change your shell's directory on exit. To keep the function, source the script by absolute path in your shell startup file. Plain `tfe` leaves your shell in place.

On normal exit TFE saves tab directories, selections, active tab, dual panes and preview settings in `session.json` beside your user bookmarks. Run `tfe --restore` to resume. Missing directories are skipped. An explicit directory takes precedence over restoration.

TFE watches both open panes for changes in their immediate directories and keeps the selected name when possible. Refresh waits for dialogs, editing, operations and recursive searches to finish. Inactive tabs reload when you select them.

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
| J | Jump to an absolute, relative or ~/ path. Use arrows and Tab to complete directories. |
| F | Search file contents with ripgrep (`rg`), using smart-case regexes |
| v / [ / ] | Toggle preview / shrink or grow the file list |
| i / I | Toggle size and date columns / Git ignore rules |
| P | Inspect properties and edit octal permissions, e.g. 644. OS restrictions apply. |
| R | Preview a bulk rename on marked files. Enter applies it. |
| a | Browse ZIP, tar, tar.gz or tgz. Type to filter. Enter extracts all, Ctrl+X extracts the highlighted entry. |
| X | Cancel the running operation |
| u | Undo the last supported file operation |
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

The built-in editor is meant for quick edits: it doesn't open files above 2 MB or 9000 lines,
and it shows tabs as 4 spaces. Lines you don't touch are saved exactly as they were,
saving goes through a temporary file, and it warns you if the file changed on disk while you were editing.

Copy, cut and delete work on the marked files, or the one under the cursor when nothing is marked.
Name searches match letters in order, so `dvw` finds `default_view.go`. Recursive results are limited to 500. The status line shows item count, selected file sizes (excluding directory contents) and available disk space. Git status indicators use Git's short codes.

The theme picker updates code, Markdown, folder and Git diff previews live. Image thumbnails retain their original colors. PNG, GIF and JPEG files up to 16 megapixels get true-color block thumbnails. Dual panes replace the preview. Press `v` or `z` to return to a preview. Below 60 columns only the focused list is visible.

## File operations

- For bulk rename, type `old=>new` to replace text, or `{n}-{name}` to number files in path order. Review the proposed names before pressing Enter. Duplicate or occupied destinations are rejected.
- On a paste conflict use **o** to overwrite, **s** to skip or **r** to generate a free name. Uppercase applies to all remaining conflicts. Esc cancels the plan. Overwrite keeps the old destination beside the new one with a `.tfe-backup` suffix. Remove backups manually when you no longer need them.
- Undo is one level deep and lasts for the session. It covers creation, rename, copy, move, extraction and permission changes. Undoing creation, copy or extraction moves the result to the system trash. TFE checks the top-level item's identity and metadata before undo. Changes inside a directory may go undetected. Linux and other freedesktop systems also support undoing trash. On Windows or macOS restore from the Recycle Bin or Trash. Permanent deletion and editor saves have no file-operation undo.
- Cancellation stops copying and extraction during streaming. Deletion and system trash operations stop between selected items. Completed items remain in place.
- Archives extract to a fresh sibling directory. Links, special files and paths outside the destination are rejected. Extracted files are private and non-executable.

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
| Git | true | Display Git status when Git is installed |
| Ignore | false | Use Git to hide ignored paths in repositories. Controls ripgrep ignore handling too. |
| Columns | false | Include sizes and modification dates when space allows |
| Bindings | {} | Map a normal-mode key to another key, e.g. `{"ctrl+t":"t"}` |
| Commands | {} | Map a normal-mode key to an executable and argument array. Arguments support `{path}` and `{dir}`. |

Commands run in the current folder without shell expansion. Choose interactive programs or pagers to keep their output visible until you exit.

## Project layout

- `main.go` starts the CLI and passes in the build version.
- `internal/app` contains the Bubble Tea model, views, navigation, previews and file operations.
- `internal/platform` handles OS-specific disk space, hidden files and cross-device errors.
- `internal/icons` maps file and folder names to icons.
- `internal/display` formats file sizes for both the UI and disk space reports.

Run `make test` or `go test ./...` from the repository root to test all packages.
