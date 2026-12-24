package tui

import (
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"

	"github.com/Szmelc-INC/Hyperspace/internal/ui"
)

// Styles are built after the config file set the palette (initStyles).
var (
	cAccent, cAccentText, cDanger, cDangerText, cSilver, cHighlight lipgloss.Color
	cBg, cSurface, cSurface2, cLine, cFg, cMuted                    lipgloss.Color

	sLogo, sVersion, sTab, sTabActive, sTabCount                      lipgloss.Style
	sCtxLive, sCtxOther                                               lipgloss.Style
	sPane, sPaneActive, sPaneTitle                                    lipgloss.Style
	sRowSel, sRowName, sRowValue, sRowDesc, sOn, sOff, sWarn, sKind   lipgloss.Style
	sFooter, sKey, sStatusOK, sStatusEr, sFilter                      lipgloss.Style
	sModal, sModalWarn, sModalTitle, sLabel, sLabelFocus, sErr, sHint lipgloss.Style
	sBadge, sBadgeOK, sBadgeBad                                       lipgloss.Style
)

func initStyles() {
	p := ui.P
	cAccent, cAccentText = lipgloss.Color(p.Accent), lipgloss.Color(p.AccentText)
	cDanger, cDangerText = lipgloss.Color(p.Danger), lipgloss.Color(p.DangerText)
	cSilver, cHighlight = lipgloss.Color(p.Silver), lipgloss.Color(p.Highlight)
	cBg, cSurface, cSurface2 = lipgloss.Color(p.Bg), lipgloss.Color(p.Surface), lipgloss.Color(p.Surface2)
	cLine, cFg, cMuted = lipgloss.Color(p.Line), lipgloss.Color(p.Fg), lipgloss.Color(p.Muted)
	white := lipgloss.Color("#ffffff")

	sLogo = lipgloss.NewStyle().Bold(true).Foreground(white).Background(cAccent).Padding(0, 1)
	sVersion = lipgloss.NewStyle().Foreground(cMuted)
	sTab = lipgloss.NewStyle().Foreground(cSilver).Padding(0, 1)
	sTabActive = lipgloss.NewStyle().Bold(true).Foreground(white).Background(cAccent).Padding(0, 1)
	sTabCount = lipgloss.NewStyle().Foreground(cMuted)
	sCtxLive = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#000000")).Background(cHighlight).Padding(0, 1)
	sCtxOther = lipgloss.NewStyle().Bold(true).Foreground(white).Background(cDanger).Padding(0, 1)

	sPane = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cLine)
	sPaneActive = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cAccentText)
	sPaneTitle = lipgloss.NewStyle().Bold(true).Foreground(cAccentText)

	sRowSel = lipgloss.NewStyle().Background(cAccent).Foreground(white).Bold(true)
	sRowName = lipgloss.NewStyle().Foreground(cFg)
	sRowValue = lipgloss.NewStyle().Foreground(cSilver)
	sRowDesc = lipgloss.NewStyle().Foreground(cMuted)
	sOn = lipgloss.NewStyle().Foreground(cAccentText)
	sOff = lipgloss.NewStyle().Foreground(cMuted)
	sWarn = lipgloss.NewStyle().Foreground(cDangerText).Bold(true)
	sKind = lipgloss.NewStyle().Foreground(cMuted)

	sFooter = lipgloss.NewStyle().Foreground(cMuted)
	sKey = lipgloss.NewStyle().Foreground(cAccentText).Bold(true)
	sStatusOK = lipgloss.NewStyle().Foreground(cHighlight)
	sStatusEr = lipgloss.NewStyle().Foreground(cDangerText).Bold(true)
	sFilter = lipgloss.NewStyle().Foreground(cSilver).Bold(true)

	sModal = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cAccentText).Padding(1, 2).Background(cSurface)
	sModalWarn = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cDangerText).Padding(1, 2).Background(cSurface)
	sModalTitle = lipgloss.NewStyle().Bold(true).Foreground(cAccentText)
	sLabel = lipgloss.NewStyle().Foreground(cSilver)
	sLabelFocus = lipgloss.NewStyle().Foreground(cAccentText).Bold(true)
	sErr = lipgloss.NewStyle().Foreground(cDangerText)
	sHint = lipgloss.NewStyle().Foreground(cMuted).Italic(true)

	sBadge = lipgloss.NewStyle().Foreground(white).Background(cAccent).Padding(0, 1)
	sBadgeOK = lipgloss.NewStyle().Foreground(lipgloss.Color("#000000")).Background(cHighlight).Padding(0, 1)
	sBadgeBad = lipgloss.NewStyle().Foreground(white).Background(cDanger).Padding(0, 1)
}

func sp(s string) *string { return &s }

// mdStyle is glamour's dark style recolored to the Szmelc palette.
func mdStyle() ansi.StyleConfig {
	s := styles.DarkStyleConfig
	p := ui.P
	s.Document.Color = sp(p.Fg)
	s.Document.Margin = nil
	s.Heading.Color = sp(p.AccentText)
	s.H1.Color = sp("#ffffff")
	s.H1.BackgroundColor = sp(p.Accent)
	s.H2.Color = sp(p.AccentText)
	s.H3.Color = sp(p.AccentText)
	s.H4.Color = sp(p.Silver)
	s.Strong.Color = sp("#ffffff")
	s.Emph.Color = sp(p.Silver)
	s.Link.Color = sp(p.AccentText)
	s.LinkText.Color = sp(p.AccentText)
	s.Code.Color = sp(p.Silver)
	s.Code.BackgroundColor = sp(p.Surface2)
	s.CodeBlock.Color = sp(p.Silver)
	s.Item.Color = sp(p.Fg)
	s.Enumeration.Color = sp(p.AccentText)
	s.BlockQuote.Color = sp(p.Muted)
	s.HorizontalRule.Color = sp(p.Line)
	if s.CodeBlock.Chroma != nil {
		c := *s.CodeBlock.Chroma
		c.Text.Color = sp(p.Silver)
		c.Keyword.Color = sp(p.AccentText)
		c.LiteralString.Color = sp(p.Highlight)
		c.LiteralNumber.Color = sp(p.Silver)
		c.Comment.Color = sp(p.Muted)
		c.NameFunction.Color = sp(p.AccentText)
		c.Background.BackgroundColor = sp(p.Surface2)
		s.CodeBlock.Chroma = &c
	}
	return s
}
