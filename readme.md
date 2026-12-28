# TFE — Terminal File Explorer

TFE is a terminal file manager for Linux, macOS, and Windows. Browse folders in tabs, move files between two panes, and preview text, images, and Git diffs. A built-in editor lets you make quick changes without leaving the file browser.

![TFE running in a terminal](assets/default.png)

## Installation

You'll need Go 1.24.2 or newer. Clone the repository and enter the project directory.

```sh
git clone https://github.com/wiktrek/file-explorer.git
cd file-explorer
```

| Platform | Run | Install directory |
| --- | --- | --- |
| Linux and macOS | `./install.sh` | `~/.local/bin` |
| Windows PowerShell | `.\install.ps1` | `%LOCALAPPDATA%\Programs\TFE` |

For content search, install [ripgrep](https://github.com/BurntSushi/ripgrep). Git enables repository status, diff previews, and updates.

## Usage

```sh
tfe               # Browse the current directory
tfe ~/Downloads   # Open a specific folder
tfe restore       # Resume your last session
tfe help          # List CLI commands
```

Press `?` to search keyboard shortcuts or `:` to find and run a command.

| Key | Action |
| --- | --- |
| ↑ / ↓ or `k` / `j` | Move the cursor |
| Enter / Backspace | Open the selection or go up a directory |
| `/` / Ctrl+F | Search names in this folder or include subfolders |
| `F` | Search file contents |
| `v` / `z` | Toggle file preview or Git diff |
| `e` | Edit a file in TFE |
| `t` / Tab / `w` | Open, switch, or close tabs |
| Space | Mark or unmark an item |
| `d` | Move to trash |
| `q` | Quit |

To **copy files between folders**, press the pipe key (`|`) to open a second pane. Mark files with Space, press `y` to copy, then use Ctrl+W to switch panes. Open the destination and press `p` to paste. Use `m` instead of `y` to move the files.

## Configuration

Run `tfe config` to edit your settings. See [config.example.json](config.example.json) for themes, visibility options, key bindings, and custom commands.

A `config.json` in the directory where you launch TFE takes precedence over your user settings. Only the user configuration can define key bindings and commands.

## Updates

Run `tfe update --check` to check for a new stable release or `tfe update` to build and install it. Keep Go and Git installed for updates. Use `tfe rollback` to restore the previous build.

## Development

```sh
go run .       # Run from source
go test ./...  # Test all packages
```
