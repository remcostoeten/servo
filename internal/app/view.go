package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewMenu() string {
	var s strings.Builder

	// Title
	title := TitleStyle.Render(m.currentMenu.Title)
	s.WriteString(title)
	s.WriteString("\n\n")

	// Breadcrumbs with depth indicator
	if len(m.menuStack) > 1 {
		// Show depth indicator
		depthText := fmt.Sprintf("Level %d/%d", len(m.menuStack), len(m.menuStack))
		depthIndicator := DepthIndicatorStyle.Render("[" + depthText + "]")
		s.WriteString(depthIndicator)
		s.WriteString("  ")

		breadcrumbs := make([]string, len(m.menuStack))
		for i, menu := range m.menuStack {
			// Clean title for breadcrumbs
			cleanTitle := strings.TrimSpace(menu.Title)

			if i == len(m.menuStack)-1 {
				// Current menu - active style with depth-based emphasis
				breadcrumbs[i] = BreadcrumbActiveStyle.Render(cleanTitle)
			} else {
				// Parent menus - show with depth-based styling
				depth := len(m.menuStack) - i
				var styledBreadcrumb string
				if depth <= 2 {
					// Recent parent - more prominent
					styledBreadcrumb = BreadcrumbRecentStyle.Render(cleanTitle)
				} else {
					// Distant parent - more subtle
					styledBreadcrumb = BreadcrumbStyle.Render(cleanTitle)
				}
				breadcrumbs[i] = styledBreadcrumb
			}
		}
		s.WriteString(strings.Join(breadcrumbs, DimStyle.Render(" › ")))
		s.WriteString("\n")

		// Navigation hint
		navHint := NavHintStyle.Render("Press Backspace to go back")
		s.WriteString(navHint)
		s.WriteString("\n\n")
	}

	if m.statusMessage != "" {
		statusBox := StatusBoxStyle
		var rendered string

		switch m.statusState {
		case StatusLevelSuccess:
			statusBox = statusBox.BorderForeground(SuccessColor)
			rendered = SuccessStyle.Render(m.statusMessage)
		case StatusLevelError:
			statusBox = statusBox.BorderForeground(ErrorColor)
			rendered = ErrorStyle.Render(m.statusMessage)
		default:
			statusBox = statusBox.BorderForeground(InfoColor)
			rendered = InfoStyle.Render(m.statusMessage)
		}

		s.WriteString(statusBox.Render(rendered))
		s.WriteString("\n\n")
	}

	// Responsive menu items - calculate visible items based on terminal height
	visibleItems := GetMenuVisibleItems(m.height)
	totalItems := len(m.currentMenu.Items)

	// Simple pagination logic
	startIdx := 0
	if m.currentMenu.Cursor >= visibleItems {
		startIdx = m.currentMenu.Cursor - visibleItems + 1
	}
	endIdx := startIdx + visibleItems
	if endIdx > totalItems {
		endIdx = totalItems
	}

	// Show pagination indicator if needed
	if totalItems > visibleItems {
		paginationInfo := fmt.Sprintf("Showing %d-%d of %d", startIdx+1, endIdx, totalItems)
		s.WriteString(DimStyle.Render(paginationInfo))
		s.WriteString("\n\n")
	}

	// Render visible menu items
	for i := startIdx; i < endIdx; i++ {
		item := m.currentMenu.Items[i]
		label := fmt.Sprintf("[%d]", i+1)
		if m.currentMenu.Cursor == i {
			cursor := "▸"
			itemText := fmt.Sprintf("%s %s %s %s", cursor, label, item.Icon, item.Name)
			s.WriteString(SelectedItemStyle.Render(itemText))
		} else {
			cursor := " "
			itemText := fmt.Sprintf("%s %s %s %s", cursor, label, item.Icon, item.Name)
			s.WriteString(ItemStyle.Render(itemText))
		}
		s.WriteString("\n")
	}

	// Help text
	s.WriteString("\n")
	if len(m.menuStack) > 1 {
		keys := []string{
			DimStyle.Render("↑↓"),
			DimStyle.Render("enter"),
			DimStyle.Render("backspace"),
			DimStyle.Render("q"),
		}
		s.WriteString(HelpStyle.Render(fmt.Sprintf("%s navigate  %s select  %s back  %s quit",
			keys[0], keys[1], keys[2], keys[3])))
	} else {
		keys := []string{
			DimStyle.Render("↑↓"),
			DimStyle.Render("enter"),
			DimStyle.Render("q"),
		}
		s.WriteString(HelpStyle.Render(fmt.Sprintf("%s navigate  %s select  %s quit",
			keys[0], keys[1], keys[2])))
	}

	// Use responsive box style
	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

func (m Model) viewRunning() string {
	if m.serverProcess == nil {
		return GetResponsiveBoxStyle(m.width).Render("Starting server...")
	}

	var s strings.Builder

	// Title
	s.WriteString(TitleStyle.Render("Server Running"))
	s.WriteString("\n\n")

	// Status box
	if m.serverProcess.Port != "" {
		statusContent := fmt.Sprintf("● Running on http://localhost:%s", m.serverProcess.Port)
		statusBox := StatusBoxStyle.
			BorderForeground(SuccessColor).
			Render(SuccessStyle.Render(statusContent))
		s.WriteString(statusBox)
	} else {
		statusContent := "○ Starting server..."
		statusBox := StatusBoxStyle.
			BorderForeground(InfoColor).
			Render(InfoStyle.Render(statusContent))
		s.WriteString(statusBox)
	}
	s.WriteString("\n")

	// Responsive output box with scrolling and filtering
	allOutput := m.serverProcess.GetAllOutput()
	outputLines := strings.Split(allOutput, "\n")

	// Apply filter if set
	if m.outputFilter != "" {
		filtered := make([]string, 0)
		filterLower := strings.ToLower(m.outputFilter)
		for _, line := range outputLines {
			if strings.Contains(strings.ToLower(line), filterLower) {
				filtered = append(filtered, line)
			}
		}
		outputLines = filtered
	}

	totalLines := len(outputLines)
	// Calculate responsive visible lines
	visibleLines := max(8, m.height-20) // Dynamic height based on terminal
	visibleLines = min(visibleLines, 25) // Cap at reasonable maximum

	start := m.outputOffset
	if start > totalLines-visibleLines {
		start = totalLines - visibleLines
	}
	if start < 0 {
		start = 0
	}

	end := start + visibleLines
	if end > totalLines {
		end = totalLines
	}

	visibleOutput := strings.Join(outputLines[start:end], "\n")
	if visibleOutput == "" {
		if m.outputFilter != "" {
			visibleOutput = fmt.Sprintf("No lines matching '%s'", m.outputFilter)
		} else {
			visibleOutput = "Waiting for output..."
		}
	}

	// Use responsive output box style
	outputBox := GetResponsiveOutputBoxStyle(m.width, m.height).Render(visibleOutput)
	s.WriteString(outputBox)

	// Scroll indicator and filter info
	infoParts := []string{}
	if totalLines > visibleLines {
		infoParts = append(infoParts, fmt.Sprintf("Lines %d-%d of %d", start+1, end, totalLines))
	}
	if m.outputFilter != "" {
		infoParts = append(infoParts, fmt.Sprintf("Filter: '%s'", m.outputFilter))
	}
	if len(infoParts) > 0 {
		s.WriteString("\n")
		s.WriteString(DimStyle.Render(strings.Join(infoParts, " | ")))
	}
	s.WriteString("\n\n")

	// Keyboard shortcuts - clean grid layout
	shortcuts := []struct {
		key  string
		desc string
	}{
		{"o", "open browser"},
		{"r", "restart"},
		{"p", "install pkg"},
		{"g", "github"},
		{"b", "background"},
		{"t", "terminal"},
		{"a", "AI assistant"},
		{"↑↓/jk", "scroll"},
		{"/", "filter"},
		{"h", "help"},
		{"q", "quit"},
	}

	var shortcutLines []string
	for _, sc := range shortcuts {
		line := fmt.Sprintf("%s %s",
			KeyStyle.Render(sc.key),
			KeyDescStyle.Render(sc.desc))
		shortcutLines = append(shortcutLines, line)
	}
	s.WriteString(strings.Join(shortcutLines, "  "))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

func (m Model) viewDockerLogs() string {
	if m.serverProcess == nil {
		return GetResponsiveBoxStyle(m.width).Render("Attaching to docker logs...")
	}

	var s strings.Builder

	s.WriteString(TitleStyle.Render("Docker Compose · Live Logs"))
	s.WriteString("\n\n")

	// Panel widths
	panelWidth := max(30, (m.width/2)-5)

	statusText := strings.Join(m.dockerStatus, "\n")
	if strings.TrimSpace(statusText) == "" {
		statusText = DimStyle.Render("Status unavailable. Press 's' to refresh.")
	}
	leftContent := fmt.Sprintf("%s\n\n%s",
		InfoStyle.Render("Container Status"),
		statusText,
	)
	leftPanel := BaseOutputBoxStyle.Copy().
		Width(panelWidth).
		Render(leftContent)

	visibleOutput, start, end, total := m.getDockerLogWindow()
	rightContent := fmt.Sprintf("%s\n\n%s",
		InfoStyle.Render("Live Logs"),
		visibleOutput,
	)
	rightPanel := BaseOutputBoxStyle.Copy().
		Width(panelWidth).
		Render(rightContent)

	s.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftPanel,
		rightPanel,
	))

	infoParts := []string{
		fmt.Sprintf("Lines %d-%d of %d", start+1, end, total),
	}
	if m.outputFilter != "" {
		infoParts = append(infoParts, fmt.Sprintf("Filter: '%s'", m.outputFilter))
	}

	s.WriteString("\n\n")
	s.WriteString(DimStyle.Render(strings.Join(infoParts, " | ")))
	s.WriteString("\n\n")

	shortcuts := []struct {
		key  string
		desc string
	}{
		{"s", "refresh status"},
		{"↑↓/jk", "scroll"},
		{"/", "filter"},
		{"q/esc", "return"},
	}

	var shortcutLines []string
	for _, sc := range shortcuts {
		line := fmt.Sprintf("%s %s",
			KeyStyle.Render(sc.key),
			KeyDescStyle.Render(sc.desc))
		shortcutLines = append(shortcutLines, line)
	}
	s.WriteString(strings.Join(shortcutLines, "  "))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

func (m Model) getDockerLogWindow() (string, int, int, int) {
	lines := append([]string{}, m.processOutput...)
	if m.outputFilter != "" {
		filtered := make([]string, 0, len(lines))
		filterLower := strings.ToLower(m.outputFilter)
		for _, line := range lines {
			if strings.Contains(strings.ToLower(line), filterLower) {
				filtered = append(filtered, line)
			}
		}
		lines = filtered
	}

	totalLines := len(lines)
	visibleLines := max(8, m.height-20)
	visibleLines = min(visibleLines, 25)

	start := m.outputOffset
	if start > totalLines-visibleLines {
		start = totalLines - visibleLines
	}
	if start < 0 {
		start = 0
	}

	end := start + visibleLines
	if end > totalLines {
		end = totalLines
	}

	var visibleOutput string
	if totalLines == 0 {
		if m.outputFilter != "" {
			visibleOutput = fmt.Sprintf("No lines matching '%s'", m.outputFilter)
		} else {
			visibleOutput = "Waiting for logs..."
		}
	} else {
		visibleOutput = strings.Join(lines[start:end], "\n")
	}

	return visibleOutput, start, end, totalLines
}

func (m Model) viewProcessLogs() string {
	if m.activeLogProcess == nil || m.activeLogProcess.Process == nil {
		return GetResponsiveBoxStyle(m.width).Render("No process selected.")
	}

	var s strings.Builder
	title := fmt.Sprintf("%s · Logs", m.activeLogProcess.Name)
	s.WriteString(TitleStyle.Render(title))
	s.WriteString("\n\n")

	if m.activeLogProcess.LogFile != "" {
		logLine := fmt.Sprintf("Log File: %s", m.activeLogProcess.LogFile)
		s.WriteString(DimStyle.Render(logLine))
		s.WriteString("\n\n")
	}

	allOutput := m.activeLogProcess.Process.GetAllOutput()
	outputLines := strings.Split(allOutput, "\n")

	if m.outputFilter != "" {
		filtered := make([]string, 0, len(outputLines))
		filterLower := strings.ToLower(m.outputFilter)
		for _, line := range outputLines {
			if strings.Contains(strings.ToLower(line), filterLower) {
				filtered = append(filtered, line)
			}
		}
		outputLines = filtered
	}

	totalLines := len(outputLines)
	visibleLines := max(8, m.height-20)
	visibleLines = min(visibleLines, 25)

	start := m.outputOffset
	if start > totalLines-visibleLines {
		start = totalLines - visibleLines
	}
	if start < 0 {
		start = 0
	}

	end := start + visibleLines
	if end > totalLines {
		end = totalLines
	}

	visibleOutput := strings.Join(outputLines[start:end], "\n")
	if visibleOutput == "" {
		if m.outputFilter != "" {
			visibleOutput = fmt.Sprintf("No lines matching '%s'", m.outputFilter)
		} else {
			visibleOutput = "Waiting for output..."
		}
	}

	outputBox := GetResponsiveOutputBoxStyle(m.width, m.height).Render(visibleOutput)
	s.WriteString(outputBox)

	infoParts := []string{
		fmt.Sprintf("Lines %d-%d of %d", start+1, end, totalLines),
	}
	if m.outputFilter != "" {
		infoParts = append(infoParts, fmt.Sprintf("Filter: '%s'", m.outputFilter))
	}
	s.WriteString("\n")
	s.WriteString(DimStyle.Render(strings.Join(infoParts, " | ")))
	s.WriteString("\n\n")

	shortcuts := []struct {
		key  string
		desc string
	}{
		{"r", "restart"},
		{"x", "stop"},
		{"↑↓/jk", "scroll"},
		{"/", "filter"},
		{"q/esc", "return"},
	}

	var shortcutLines []string
	for _, sc := range shortcuts {
		line := fmt.Sprintf("%s %s",
			KeyStyle.Render(sc.key),
			KeyDescStyle.Render(sc.desc))
		shortcutLines = append(shortcutLines, line)
	}
	s.WriteString(strings.Join(shortcutLines, "  "))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

func (m Model) viewBuilding() string {
	if m.buildProcess == nil {
		return GetResponsiveBoxStyle(m.width).Render("Starting build...")
	}

	var s strings.Builder

	// Title
	s.WriteString(TitleStyle.Render(m.buildProcess.TaskName))
	s.WriteString("\n\n")

	// Status
	if m.buildProcess.IsDone() {
		statusBox := StatusBoxStyle.
			BorderForeground(SuccessColor).
			Render(SuccessStyle.Render("[ok] Build completed"))
		s.WriteString(statusBox)
		s.WriteString("\n")
		s.WriteString(DimStyle.Render("Returning to menu..."))
	} else {
		statusBox := StatusBoxStyle.
			BorderForeground(InfoColor).
			Render(SpinnerStyle.Render("○ Building..."))
		s.WriteString(statusBox)
	}
	s.WriteString("\n\n")

	// Output - responsive height
	outputLines := max(8, m.height-18)
	outputLines = min(outputLines, 20)
	output := m.buildProcess.GetRecentOutput(outputLines)
	outputBox := GetResponsiveOutputBoxStyle(m.width, m.height).Render(output)
	s.WriteString(outputBox)

	s.WriteString("\n\n")
	s.WriteString(HelpStyle.Render(fmt.Sprintf("%s cancel", KeyStyle.Render("ctrl+c"))))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

func (m Model) viewDeploying() string {
	if m.buildProcess == nil {
		return GetResponsiveBoxStyle(m.width).Render("Starting deployment...")
	}

	var s strings.Builder

	// Title
	s.WriteString(TitleStyle.Render(m.buildProcess.TaskName))
	s.WriteString("\n\n")

	// Status
	if m.buildProcess.IsDone() {
		statusBox := StatusBoxStyle.
			BorderForeground(SuccessColor).
			Render(SuccessStyle.Render("[ok] Deployment completed"))
		s.WriteString(statusBox)
		s.WriteString("\n")
		s.WriteString(DimStyle.Render("Returning to menu..."))
	} else {
		statusBox := StatusBoxStyle.
			BorderForeground(InfoColor).
			Render(SpinnerStyle.Render("○ Deploying..."))
		s.WriteString(statusBox)
	}
	s.WriteString("\n\n")

	// Output - responsive height
	outputLines := max(8, m.height-18)
	outputLines = min(outputLines, 20)
	output := m.buildProcess.GetRecentOutput(outputLines)
	outputBox := GetResponsiveOutputBoxStyle(m.width, m.height).Render(output)
	s.WriteString(outputBox)

	s.WriteString("\n\n")
	s.WriteString(HelpStyle.Render(fmt.Sprintf("%s cancel", KeyStyle.Render("ctrl+c"))))

	return GetResponsiveBoxStyle(m.width).Render(s.String())
}

// renderProcessStatusBar renders a status bar showing running processes with shortcuts
func (m Model) renderProcessStatusBar() string {
	if len(m.runningOrder) == 0 {
		return ""
	}

	var parts []string
	parts = append(parts, DimStyle.Render("Running:"))

	for i, key := range m.runningOrder {
		if i >= 9 { // Only show first 9 processes (Shift+1 to Shift+9)
			break
		}
		rp := m.runningProcesses[key]
		if rp == nil {
			continue
		}

		// Create status indicator
		statusIcon := "●"
		var statusStyle lipgloss.Style
		if rp.Port != "" {
			statusStyle = SuccessStyle
		} else {
			statusStyle = InfoStyle
		}

		// Truncate name if too long
		name := rp.Name
		if len(name) > 15 {
			name = name[:12] + "..."
		}

		// Format: [!1] ● Name (:port)
		shortcutKey := KeyStyle.Render(fmt.Sprintf("!%d", i+1))
		portInfo := ""
		if rp.Port != "" {
			portInfo = DimStyle.Render(fmt.Sprintf(":%s", rp.Port))
		}
		processInfo := fmt.Sprintf("%s %s %s%s",
			shortcutKey,
			statusStyle.Render(statusIcon),
			DimStyle.Render(name),
			portInfo,
		)
		parts = append(parts, processInfo)
	}

	statusContent := strings.Join(parts, "  ")

	// Apply status bar style with full width
	return ProcessStatusBarStyle.Width(m.width - 4).Render(statusContent)
}
