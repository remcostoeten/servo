package app

import (
	"fmt"
	"strings"
)

func (m Model) viewProcessDashboard() string {
	var s strings.Builder

	s.WriteString(TitleStyle.Render("Process Dashboard"))
	s.WriteString("\n\n")

	if len(m.runningOrder) == 0 {
		s.WriteString(DimStyle.Render("No processes running"))
		s.WriteString("\n\n")
	} else {
		for idx, key := range m.runningOrder {
			proc := m.runningProcesses[key]
			if proc == nil {
				continue
			}
			cursor := " "
			lineStyle := ItemStyle
			if idx == m.dashboardCursor {
				cursor = "▸"
				lineStyle = SelectedItemStyle
			}

			portInfo := ""
			if proc.Port != "" {
				portInfo = fmt.Sprintf(" on port %s", proc.Port)
			} else if proc.Process != nil && proc.Process.Port != "" {
				portInfo = fmt.Sprintf(" on port %s", proc.Process.Port)
			}

			statusLine := fmt.Sprintf("%s %s %s%s",
				cursor,
				SuccessStyle.Render("[running]"),
				proc.Name,
				portInfo,
			)
			s.WriteString(lineStyle.Render(statusLine))
			s.WriteString("\n")

			infoLine := fmt.Sprintf("    Dir: %s", proc.WorkDir)
			s.WriteString(DimStyle.Render(infoLine))
			s.WriteString("\n")

			if proc.LogFile != "" {
				logLine := fmt.Sprintf("    Log: %s", proc.LogFile)
				s.WriteString(DimStyle.Render(logLine))
				s.WriteString("\n")
			}

			if proc.Detached {
				s.WriteString(DimStyle.Render("    (background)"))
				s.WriteString("\n")
			}

			s.WriteString("\n\n")
		}
	}

	// Actions
	s.WriteString(AccentStyle.Render("Actions:"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  enter/l  - View logs"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  r        - Restart selected"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  x        - Stop selected"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  S        - Stop all"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  ↑↓/jk    - Navigate"))
	s.WriteString("\n")
	s.WriteString(ItemStyle.Render("  q/back   - Back to menu"))
	s.WriteString("\n\n")

	s.WriteString(HelpStyle.Render("Use enter or 'l' to inspect logs while the process keeps running"))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}
