package theme

import "github.com/charmbracelet/lipgloss"

var (
	// Colors — anime/galgame palette
	Primary   = lipgloss.Color("#FF85A1") // sakura pink
	Secondary = lipgloss.Color("#C9A0DC") // lavender
	Success   = lipgloss.Color("#A8E6CF") // mint green
	Warning   = lipgloss.Color("#FFD3B6") // peach
	Error     = lipgloss.Color("#FF6B8A") // rose red
	Muted     = lipgloss.Color("#9B8EA8") // muted purple
	Text      = lipgloss.Color("#FFE4F0") // soft pink-white
	Dim       = lipgloss.Color("#5C4A6B") // dim purple
	White     = lipgloss.Color("#FFFFFF")

	// NTR mode accent colors
	NTRAccent  = lipgloss.Color("#8B0000") // deep red
	NTRPrimary = lipgloss.Color("#CC2244") // crimson

	// Styles
	BoldStyle     = lipgloss.NewStyle().Bold(true)
	MutedStyle    = lipgloss.NewStyle().Foreground(Muted)
	ErrorStyle    = lipgloss.NewStyle().Foreground(Error).Bold(true)
	SuccessText   = lipgloss.NewStyle().Foreground(Success)
	WarningText   = lipgloss.NewStyle().Foreground(Warning)
	PrimaryText   = lipgloss.NewStyle().Foreground(Primary)
	SecondaryText = lipgloss.NewStyle().Foreground(Secondary)
	DimText       = lipgloss.NewStyle().Foreground(Dim)

	// Component styles
	StatusBar = lipgloss.NewStyle().
			Foreground(Muted).
			PaddingLeft(1)

	ToolName = lipgloss.NewStyle().
			Foreground(Secondary).
			Bold(true)

	UserLabel = lipgloss.NewStyle().
			Foreground(Primary).
			Bold(true)

	AssistantLabel = lipgloss.NewStyle().
			Foreground(Secondary).
			Bold(true)

	PermissionBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Warning).
			Padding(0, 1)

	InputPrompt = lipgloss.NewStyle().
			Foreground(Primary).
			Bold(true)

	Spinner = lipgloss.NewStyle().
		Foreground(Primary)
)

// ModeColors returns primary color for the given waifu mode
func ModeColor(mode string) lipgloss.Color {
	if mode == "ntr" {
		return NTRPrimary
	}
	return Primary
}

// ModeBadge returns a styled mode badge string
func ModeBadge(mode string) string {
	if mode == "ntr" {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(NTRAccent).
			Bold(true).
			Padding(0, 1).
			Render("NTR")
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#E05080")).
		Bold(true).
		Padding(0, 1).
		Render("纯爱")
}
