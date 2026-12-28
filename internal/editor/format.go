package editor

import "strings"

// Indent turns leading groups of spaces back into tabs
func Indent(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	spaces := len(line) - len(trimmed)
	return strings.Repeat("\t", spaces/TabWidth) + strings.Repeat(" ", spaces%TabWidth) + trimmed
}

const TabWidth = 4

func Expand(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

type Format struct {
	raw, shown []string
	tabs, crlf bool
	endings    []string
}

func New(text string) Format {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	raw := strings.Split(text, "\n")
	endings := make([]string, len(raw))
	for i := 0; i < len(raw)-1; i++ {
		endings[i] = "\n"
		if strings.HasSuffix(raw[i], "\r") {
			endings[i] = "\r\n"
			raw[i] = strings.TrimSuffix(raw[i], "\r")
		}
	}
	return Format{raw: raw, shown: strings.Split(Expand(normalized), "\n"), tabs: strings.HasPrefix(text, "\t") || strings.Contains(text, "\n\t"), crlf: strings.Contains(text, "\r\n"), endings: endings}
}

// Align unchanged lines in order. Changed lines retain their own indentation
// and any tabs in the unchanged prefix and suffix.
func (f Format) Restore(text string) string {
	out := strings.Split(text, "\n")
	endings := make([]string, len(out))
	positions := map[string][]int{}
	for i, s := range f.shown {
		positions[s] = append(positions[s], i)
	}
	old, start := 0, 0
	gap := func(end, stop int) {
		for i := start; i < end; i++ {
			j := old + i - start
			if j < stop {
				endings[i] = f.endings[j]
				out[i] = preserve(f.raw[j], out[i])
			} else if f.tabs {
				out[i] = Indent(out[i])
			}
		}
	}
	for i, s := range out {
		indices := positions[s]
		for len(indices) > 0 && indices[0] < old {
			indices = indices[1:]
		}
		positions[s] = indices
		if len(indices) == 0 {
			continue
		}
		j := indices[0]
		if expected := old + i - start; expected < len(f.shown) && f.shown[expected] == s {
			j = expected
		}
		gap(i, j)
		endings[i] = f.endings[j]
		out[i] = f.raw[j]
		old, start = j+1, i+1
	}
	gap(len(out), len(f.raw))
	sep := "\n"
	if f.crlf {
		sep = "\r\n"
	}
	var result strings.Builder
	for i, line := range out {
		result.WriteString(line)
		if i+1 < len(out) {
			if endings[i] == "" {
				endings[i] = sep
			}
			result.WriteString(endings[i])
		}
	}
	return result.String()
}
func preserve(raw, line string) string {
	a, b := 0, len(raw)
	rest := line
	for a < b {
		part := Expand(raw[a : a+1])
		if !strings.HasPrefix(rest, part) {
			break
		}
		rest = rest[len(part):]
		a++
	}
	for b > a {
		part := Expand(raw[b-1 : b])
		if !strings.HasSuffix(rest, part) {
			break
		}
		rest = rest[:len(rest)-len(part)]
		b--
	}
	return raw[:a] + rest + raw[b:]
}
