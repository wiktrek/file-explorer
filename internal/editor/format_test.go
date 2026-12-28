package editor

import "testing"

func TestMixedWhitespace(t *testing.T) {
	raw := "\talpha\tvalue\n    beta\n\t  gamma\n"
	got := New(raw).Restore("    changed    value\n    edited\n      gamma\n")
	if got != "\tchanged\tvalue\n    edited\n\t  gamma\n" {
		t.Fatalf("%q", got)
	}
}

func TestMixedEndings(t *testing.T) {
	raw := "one\r\ntwo\nthree\r\n"
	if got := New(raw).Restore("one\nchanged\nthree\n"); got != "one\r\nchanged\nthree\r\n" {
		t.Fatalf("%q", got)
	}
}
