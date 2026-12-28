package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// moveToTrash sends path to the Recycle Bin through PowerShell. The path goes
// in an environment variable so it never needs quoting.
func moveToTrash(path string, undo ...*change) error {
	const script = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName Microsoft.VisualBasic
$p = $env:TFE_TRASH_PATH
if (Test-Path -LiteralPath $p -PathType Container) {
	[Microsoft.VisualBasic.FileIO.FileSystem]::DeleteDirectory($p, 'OnlyErrorDialogs', 'SendToRecycleBin')
} else {
	[Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile($p, 'OnlyErrorDialogs', 'SendToRecycleBin')
}`
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "TFE_TRASH_PATH="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s", strings.SplitN(msg, "\n", 2)[0])
		}
		return err
	}
	return nil
}
