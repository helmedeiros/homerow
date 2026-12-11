package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/helmedeiros/homerow/internal/adapters/report"
	"github.com/helmedeiros/homerow/internal/app"
)

type showStatsMsg struct{ back mapScreen }

type statsScreen struct {
	back  mapScreen
	stats app.Stats
}

func (s statsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case "esc", "q", "s":
		return s.back, nil
	case "ctrl+c":
		return s, tea.Quit
	}
	return s, nil
}

const statsGap = "   "

func (s statsScreen) View() string {
	left := report.Overview(s.stats)
	if sessions := report.Sessions(s.stats.Sessions); sessions != "" {
		left += "\n" + sessions
	}
	body := strings.TrimSuffix(left, "\n")
	if heat := report.PaintedHeatMap(s.stats.Mistakes, paintHeat); heat != "" {
		right := "\n\nMisses by key\n\n" + strings.TrimSuffix(heat, "\n")
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, statsGap, right)
	}
	return body + "\n\n" + mutedStyle.Render("esc back")
}

func paintHeat(key rune, text string) string {
	style := lipgloss.NewStyle().Foreground(fingerColors[fingerOf(key)])
	if text == "·" {
		style = style.Faint(true)
	}
	return style.Render(text)
}
