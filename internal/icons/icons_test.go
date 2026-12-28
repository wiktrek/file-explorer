package icons

import (
	"strings"
	"testing"
)

func TestAliasesLowercase(t *testing.T) {
	for k, v := range aliases {
		if k != strings.ToLower(k) {
			t.Errorf("alias %q can never match, names are lowercased", k)
		}
		if icons[v] == "" {
			t.Errorf("alias %q points to missing icon %q", k, v)
		}
		if icons[k] != "" {
			t.Errorf("alias %q is shadowed by an icon", k)
		}
	}
}
