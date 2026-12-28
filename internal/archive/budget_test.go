package archive

import (
	"bytes"
	"strings"
	"testing"
)

func TestLimits(t *testing.T) {
	for _, b := range []*Budget{NewBudget(4, 1, -1), NewBudget(50, 1, 4)} {
		var out bytes.Buffer
		if b.Entry() != nil || b.Entry() == nil {
			t.Fatal("entry limit")
		}
		if b.Copy(&out, strings.NewReader("1234")) != nil || b.Copy(&out, strings.NewReader("5")) == nil || out.String() != "1234" {
			t.Fatal(out.String())
		}
	}
}
