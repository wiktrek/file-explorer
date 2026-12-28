package filesystem

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCleanupLeavesLateArrivals(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
	if e := os.Mkdir(src, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(src, "before"), []byte("before"), 0600); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	if _, e := Copy(ctx, src, dst, nil); e != nil {
		t.Fatal(e)
	}
	var entries []verifiedEntry
	if e := verify(ctx, src, dst, &entries); e != nil {
		t.Fatal(e)
	}
	late := filepath.Join(src, "late")
	if e := os.WriteFile(late, []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	if removeVerified(entries) == nil {
		t.Fatal("expected incomplete cleanup")
	}
	if b, e := os.ReadFile(late); e != nil || string(b) != "new" {
		t.Fatal(e, string(b))
	}
}
func TestExclusiveMoveAndCancellation(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	for _, p := range []string{a, b} {
		if e := os.WriteFile(p, []byte(p), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if RenameExclusive(a, b) == nil {
		t.Fatal("overwrote destination")
	}
	if data, e := os.ReadFile(b); e != nil || string(data) != b {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := SnapshotContext(ctx, d); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
