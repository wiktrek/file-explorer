package main

import (
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Bound both the amount of output retained and the time Git can spend on a preview.
func diffPreview(path string) *preview {
	p := &preview{path: path, isText: true}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "--literal-pathspecs", "-c", "core.fsmonitor=false", "diff", "--no-color", "--no-ext-diff", "--no-textconv", "HEAD", "--", filepath.Base(path))
	cmd.Dir = filepath.Dir(path)
	out, err := cmd.StdoutPipe()
	if err != nil {
		p.err = err
		return p
	}
	if err = cmd.Start(); err != nil {
		p.err = err
		return p
	}
	data, err := io.ReadAll(io.LimitReader(out, maxPreviewBytes+1))
	truncated := len(data) > maxPreviewBytes
	if truncated || err != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	switch {
	case err != nil:
		p.err = err
	case truncated:
		data = data[:maxPreviewBytes]
	case waitErr != nil:
		p.text = "Git diff unavailable (requires a repository with HEAD)"
	case len(data) == 0:
		p.text = "No changes against HEAD (untracked files excluded)"
	}
	if len(data) == 0 {
		return p
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = sanitizeLine(line)
		p.highlighted = append(p.highlighted, line)
	}
	if truncated {
		p.highlighted = append(p.highlighted, "…")
	}
	return p
}

func colorDiffLine(line string) string {
	switch {
	case strings.HasPrefix(line, "+"):
		line = infoStyle.Render(line)
	case strings.HasPrefix(line, "-"):
		line = errorStyle.Render(line)
	case strings.HasPrefix(line, "@@"):
		line = labelStyle.Render(line)
	}
	return line
}
