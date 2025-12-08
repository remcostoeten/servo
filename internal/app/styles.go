package app

import (
	"github.com/charmbracelet/lipgloss"
	"servo/internal/theme"
)

// Global style variables that can be updated dynamically
var (
	// Current theme colors (can be updated by RebuildStyles)
	bgColor      lipgloss.Color
	cardBg       lipgloss.Color
	borderColor  lipgloss.Color
	borderAccent lipgloss.Color

	textPrimary   lipgloss.Color
	textSecondary lipgloss.Color
	textMuted     lipgloss.Color
	textDim       lipgloss.Color

	accentPrimary lipgloss.Color
	accentHover   lipgloss.Color

	successColor lipgloss.Color
	warningColor lipgloss.Color
	errorColor   lipgloss.Color
	infoColor    lipgloss.Color

	// Base styles (without width/height constraints)
	BaseBoxStyle lipgloss.Style

	TitleStyle lipgloss.Style

	SelectedItemStyle lipgloss.Style

	ItemStyle lipgloss.Style

	HelpStyle lipgloss.Style

	SuccessStyle lipgloss.Style

	ErrorStyle lipgloss.Style

	WarningStyle lipgloss.Style

	InfoStyle lipgloss.Style

	AccentStyle lipgloss.Style

	DimStyle lipgloss.Style

	SpinnerStyle lipgloss.Style

	BaseOutputBoxStyle lipgloss.Style

	BreadcrumbStyle lipgloss.Style

	BreadcrumbActiveStyle lipgloss.Style

	BreadcrumbRecentStyle lipgloss.Style

	DepthIndicatorStyle lipgloss.Style

	NavHintStyle lipgloss.Style

	StatusBoxStyle lipgloss.Style

	KeyStyle lipgloss.Style

	KeyDescStyle lipgloss.Style

	// Process status bar style (shows running processes at bottom)
	ProcessStatusBarStyle lipgloss.Style

	// Color exports for use in other packages
	SuccessColor lipgloss.Color
	ErrorColor   lipgloss.Color
	InfoColor    lipgloss.Color
)

func init() {
	// Initialize with default theme (dark monochrome)
	RebuildStyles(theme.DarkMonochromeTheme())
}

// RebuildStyles rebuilds all styles with the given theme
// This allows instant theme switching without restarting the application
func RebuildStyles(t theme.Theme) {
	// Update colors from theme
	bgColor = t.BgColor
	cardBg = t.CardBg
	borderColor = t.BorderColor
	borderAccent = t.BorderAccent

	textPrimary = t.TextPrimary
	textSecondary = t.TextSecondary
	textMuted = t.TextMuted
	textDim = t.TextDim

	accentPrimary = t.AccentPrimary
	accentHover = t.AccentHover

	successColor = t.SuccessColor
	warningColor = t.WarningColor
	errorColor = t.ErrorColor
	infoColor = t.InfoColor

	// Rebuild all styles with new colors
	BaseBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(2, 4)

	TitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(textPrimary).
		MarginBottom(1)

	SelectedItemStyle = lipgloss.NewStyle().
		Foreground(accentHover).
		Bold(true).
		Background(cardBg).
		PaddingLeft(2).
		PaddingRight(2).
		MarginLeft(0)

	ItemStyle = lipgloss.NewStyle().
		Foreground(textSecondary).
		PaddingLeft(2)

	HelpStyle = lipgloss.NewStyle().
		Foreground(textMuted).
		Italic(true).
		MarginTop(1)

	SuccessStyle = lipgloss.NewStyle().
		Foreground(successColor).
		Bold(true)

	ErrorStyle = lipgloss.NewStyle().
		Foreground(errorColor).
		Bold(true)

	WarningStyle = lipgloss.NewStyle().
		Foreground(warningColor).
		Bold(true)

	InfoStyle = lipgloss.NewStyle().
		Foreground(infoColor).
		Bold(true)

	AccentStyle = lipgloss.NewStyle().
		Foreground(accentPrimary).
		Bold(true)

	DimStyle = lipgloss.NewStyle().
		Foreground(textDim)

	SpinnerStyle = lipgloss.NewStyle().
		Foreground(textMuted).
		Bold(true)

	BaseOutputBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Background(cardBg).
		Padding(1, 2).
		Foreground(textSecondary)

	BreadcrumbStyle = lipgloss.NewStyle().
		Foreground(textMuted)

	BreadcrumbActiveStyle = lipgloss.NewStyle().
		Foreground(textSecondary).
		Bold(true)

	BreadcrumbRecentStyle = lipgloss.NewStyle().
		Foreground(textPrimary)

	DepthIndicatorStyle = lipgloss.NewStyle().
		Foreground(infoColor).
		Bold(true).
		Italic(true)

	NavHintStyle = lipgloss.NewStyle().
		Foreground(textMuted).
		Italic(true)

	StatusBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderAccent).
		Padding(0, 2).
		Foreground(textSecondary).
		MarginBottom(1)

	KeyStyle = lipgloss.NewStyle().
		Foreground(textPrimary).
		Bold(true).
		Background(cardBg).
		Padding(0, 1)

	KeyDescStyle = lipgloss.NewStyle().
		Foreground(textMuted)

	// Process status bar style for showing running processes
	ProcessStatusBarStyle = lipgloss.NewStyle().
		Foreground(textSecondary).
		Background(cardBg).
		Padding(0, 2).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(borderColor)

	// Update exported colors
	SuccessColor = successColor
	ErrorColor = errorColor
	InfoColor = infoColor
}

// Responsive style helpers that adapt to terminal dimensions

// GetResponsiveBoxStyle returns a box style that adapts to the terminal width
func GetResponsiveBoxStyle(width int) lipgloss.Style {
	// Calculate optimal box width: leave margin for borders and padding
	maxWidth := width - 8 // Account for border (4) + padding (4)
	if maxWidth < 40 {    // Minimum comfortable width
		maxWidth = 40
	}
	if maxWidth > 120 {   // Maximum width for readability
		maxWidth = 120
	}

	return BaseBoxStyle.Width(maxWidth)
}

// GetResponsiveOutputBoxStyle returns an output box style that adapts to terminal dimensions
func GetResponsiveOutputBoxStyle(width, height int) lipgloss.Style {
	// Calculate output box dimensions
	maxWidth := width - 12 // Account for border (4) + padding (8)
	if maxWidth < 30 {
		maxWidth = 30
	}
	if maxWidth > 100 {
		maxWidth = 100
	}

	// Calculate output height: leave space for title, status, and help
	maxHeight := height - 15 // Space for UI elements
	if maxHeight < 8 {
		maxHeight = 8
	}
	if maxHeight > 20 {
		maxHeight = 20
	}

	return BaseOutputBoxStyle.Width(maxWidth).Height(maxHeight)
}

// GetMenuVisibleItems calculates how many menu items can be displayed
func GetMenuVisibleItems(height int) int {
	// Account for title (2), breadcrumbs (2-4), status (2-4), help (2), padding
	availableHeight := height - 12 // Conservative estimate
	if availableHeight < 3 {
		return 3 // Minimum items to show
	}
	if availableHeight > 15 {
		return 15 // Maximum items for good UX
	}
	return availableHeight
}

// Helper functions for min/max since they're not built-in in Go versions < 1.21
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
