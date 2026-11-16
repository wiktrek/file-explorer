# TFE - Terminal File Explorer
## TFE is my take on file explorers it works in a terminal
> [!WARNING]
> TFE is still in early development. Please use it only if you know what you are doing and in a safe environment.  

![](./assets/default.png)
# What I want to add in the future:
- smb
# Things I already added
- reading files
- moving files to the trash (macOS Trash, freedesktop trash on Linux, Recycle Bin on Windows) or deleting them for good
- marking several files to copy, move or delete together
- sorting by name, size or modified date
- opening files with their default app
- file details in the preview (size, date, permissions, symlink target)
- copy/move/delete run in the background with progress
- modifying files (open `$EDITOR`)
- editor inside file-explorer (`e`)
- renaming files
- creating files and folders
- moving files
- clipboard (copy/cut and paste, folders too)
- copy path to the system clipboard
- icons
- copying files
- searching files
- searching multiple folders (`ctrl+f`, or `tab` while searching)
- previewing text files (with syntax highlighting)
- previewing folders
- hidden files toggle
# Installation
### For now you need to clone the repository and run it yourself using
```bash
go run .
```
# Config
TFE reads `config.json` from the current folder, or from your config folder
(`~/.config/tfe/config.json` on Linux, `~/Library/Application Support/tfe/config.json` on macOS,
`%AppData%\tfe\config.json` on Windows). See [config.example.json](./config.example.json).

| Option | Default | |
| --- | --- | --- |
| `DefaultPath` | current folder | where TFE starts |
| `HidePath` | `false` | hide the current path in the header |
| `Keybinds` | `true` | show the keybinds at the bottom |
| `ShowHidden` | `true` | show dotfiles (toggle with `.`) |
# Keybinds
| Key | |
| --- | --- |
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
# Known bugs
- none that I know of right now

Yes I know that I'm bad at naming things