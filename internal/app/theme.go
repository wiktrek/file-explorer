package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	themeNames                                           = []string{"harbor", "fern", "clay", "iris", "terminal", "mono"}
	accentColor                                          lipgloss.TerminalColor
	paneStyle, titleStyle, dirStyle, cursorStyle         lipgloss.Style
	dimStyle, errorStyle, infoStyle, labelStyle          lipgloss.Style
	clipCutStyle, clipCopyStyle, markStyle, activeButton lipgloss.Style
	buttonStyle                                          = lipgloss.NewStyle().Padding(0, 1)
)

func init() { applyTheme("") }

func applyTheme(name string) {
	adaptive := func(light, dark string) lipgloss.TerminalColor {
		return lipgloss.AdaptiveColor{Light: light, Dark: dark}
	}
	var border, muted, good, bad, warn, ink, selection, text lipgloss.TerminalColor
	border = adaptive("#a1acb6", "#515e70")
	muted = adaptive("#576579", "#97a6ba")
	good = adaptive("#207050", "#85cfab")
	bad = adaptive("#b13746", "#ff9298")
	warn = adaptive("#915416", "#eabb7c")
	ink = adaptive("#fafbfc", "#16202b")
	text = adaptive("#16202b", "#eef3fa")
	switch name {
	case "", "harbor":
		accentColor = adaptive("#215e94", "#8bc5ef")
		selection = adaptive("#d4e8f7", "#293f56")
	case "fern":
		accentColor = adaptive("#256751", "#94d4ae")
		selection = adaptive("#d4ebde", "#244738")
	case "clay":
		accentColor = adaptive("#974828", "#f0aa88")
		selection = adaptive("#f7dfcf", "#53352d")
	case "iris":
		accentColor = adaptive("#64489b", "#c4aff5")
		selection = adaptive("#e7defa", "#403456")
	default:
		accentColor = lipgloss.Color("6")
		if name != "terminal" && name != "mono" {
			accentColor = lipgloss.Color(name)
		}
		border, muted = lipgloss.Color("8"), lipgloss.Color("8")
		good, bad, warn = lipgloss.Color("2"), lipgloss.Color("1"), lipgloss.Color("3")
		ink = lipgloss.Color("0")
	}
	base := lipgloss.NewStyle()
	cursorStyle = base.Reverse(true)
	if selection != nil {
		cursorStyle = base.Foreground(text).Background(selection)
	}
	titleStyle = buttonStyle.Bold(true).Foreground(ink).Background(accentColor)
	if name == "mono" {
		accentColor = lipgloss.NoColor{}
		border, muted, good, bad, warn = accentColor, accentColor, accentColor, accentColor, accentColor
		titleStyle = buttonStyle.Bold(true).Reverse(true)
	}
	paneStyle = base.Border(lipgloss.NormalBorder(), false).BorderForeground(border).Padding(1, 2)
	dirStyle = base.Foreground(accentColor).Bold(true)
	labelStyle = dirStyle
	dimStyle = base.Foreground(muted).Faint(name == "mono")
	infoStyle = base.Foreground(good)
	errorStyle = base.Foreground(bad).Bold(true)
	clipCutStyle = base.Foreground(warn)
	clipCopyStyle = infoStyle
	markStyle = clipCutStyle.Bold(true)
	activeButton = cursorStyle.Padding(0, 1)
}

func gitStyle(tag string) lipgloss.Style {
	switch {
	case strings.ContainsAny(tag, "DU") || tag == "AA":
		return errorStyle
	case tag == "??" || strings.Contains(tag, "A"):
		return infoStyle
	default:
		return clipCutStyle
	}
}

func (m model) themeBar() string {
	var items []string
	for i, name := range themeNames {
		item := " " + name + " "
		if i == m.scroll {
			item = titleStyle.Render("‹" + name + "›")
		} else {
			item = dimStyle.Render(item)
		}
		items = append(items, item)
	}
	bar := "Theme  " + strings.Join(items, " ")
	if ansi.StringWidth(bar) > m.width {
		bar = fmt.Sprintf("Theme  ‹ %s ›  %d/%d", titleStyle.Render(themeNames[m.scroll]), m.scroll+1, len(themeNames))
	}
	for _, hint := range []string{"   ← → preview · enter save · esc cancel", "   enter save · esc cancel"} {
		if ansi.StringWidth(bar)+ansi.StringWidth(hint) <= m.width {
			return bar + dimStyle.Render(hint)
		}
	}
	return ansi.Truncate(bar, m.width, "…")
}

func (m *model) themeKey(key string) {
	switch key {
	case "left", "up", "h", "k", "shift+tab":
		m.scroll = (m.scroll + len(themeNames) - 1) % len(themeNames)
	case "right", "down", "l", "j", "tab":
		m.scroll = (m.scroll + 1) % len(themeNames)
	case "enter", "esc", "q":
		if key == "enter" {
			m.config.Theme = themeNames[m.scroll]
			if err := saveTheme(m.config.Theme); err != nil {
				m.setError(fmt.Errorf("theme active for this session only: %w", err))
			} else {
				m.setStatus("Theme saved · " + m.config.Theme)
			}
		}
		m.panel = ""
		applyTheme(m.config.Theme)
		if key != "enter" {
			m.clearPreviews()
		}
		m.fixOffset()
		return
	default:
		return
	}
	applyTheme(themeNames[m.scroll])
	m.clearPreviews()
}

func saveTheme(name string) error {
	paths := configPaths()
	if len(paths) < 2 {
		return fmt.Errorf("user configuration directory unavailable")
	}
	path := paths[1]
	fields := map[string]json.RawMessage{}
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &fields); err != nil {
			return err
		}
		if fields == nil {
			return fmt.Errorf("expected a configuration object")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for k := range fields {
		if strings.EqualFold(k, "theme") {
			delete(fields, k)
		}
	}
	fields["Theme"], err = json.Marshal(name)
	if err != nil {
		return err
	}
	data, err = json.MarshalIndent(fields, "", "    ")
	if err != nil {
		return err
	}
	return writePrivate(path, append(data, '\n'))
}
