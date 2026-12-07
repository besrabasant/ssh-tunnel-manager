// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const (
	// comicButtonInnerPadding keeps Fyne buttons compact.
	comicButtonInnerPadding = 3
	// comicButtonHeight and comicActionButtonWidth define compact, wide row actions.
	comicButtonHeight      = 32
	comicActionButtonWidth = 92
	actionIconSize         = 14
	actionFocusStrokeWidth = 1
	// comicBrowseButtonWidth gives the file picker enough room for its label.
	comicBrowseButtonWidth = 104
	// comicDotSpacing and comicDotSize define the decorative halftone repeat.
	comicDotSpacing = 11
	comicDotSize    = 2
	// comicHeaderHeight and comicHeaderTitleSize define masthead typography.
	comicHeaderHeight    = 102
	comicHeaderTitleSize = 29
	// profileNameSize sets the condensed profile heading size.
	profileNameSize = 20
)

var (
	//go:embed assets/DejaVuSansCondensed-Bold.ttf
	condensedFontData []byte

	// comicInk, comicPaper, and the accent colors are shared visual tokens.
	comicInk          = color.NRGBA{R: 0x12, G: 0x18, B: 0x24, A: 0xFF}
	comicPanelSurface = color.NRGBA{R: 0x1B, G: 0x24, B: 0x32, A: 0xFF}
	comicRaised       = color.NRGBA{R: 0x24, G: 0x30, B: 0x40, A: 0xFF}
	comicPaper        = color.NRGBA{R: 0xF3, G: 0xEB, B: 0xDD, A: 0xFF}
	comicMuted        = color.NRGBA{R: 0xB7, G: 0xC1, B: 0xCC, A: 0xFF}
	comicPrimary      = color.NRGBA{R: 0x19, G: 0x6A, B: 0x7A, A: 0xFF}
	comicCyan         = color.NRGBA{R: 0x24, G: 0xD7, B: 0xE7, A: 0xFF}
	comicMagenta      = color.NRGBA{R: 0xF0, G: 0x4F, B: 0x9B, A: 0xFF}
	comicGreen        = color.NRGBA{R: 0x50, G: 0xD6, B: 0x9B, A: 0xFF}
	comicAmber        = color.NRGBA{R: 0xF2, G: 0xC1, B: 0x65, A: 0xFF}
	comicError        = color.NRGBA{R: 0xF1, G: 0x6F, B: 0x78, A: 0xFF}
	comicHalftone     = color.NRGBA{R: 0x24, G: 0xD7, B: 0xE7, A: 0x24}
	comicColors       = comicPalette()
	condensedFont     = fyne.NewStaticResource("DejaVuSansCondensed-Bold.ttf", condensedFontData)
)

// comicTheme defines the ink, paper, and neon palette used throughout the desktop app.
type comicTheme struct{ base fyne.Theme }

// newComicTheme creates the desktop theme while retaining Fyne's standard icons.
func newComicTheme() fyne.Theme { return &comicTheme{base: theme.DefaultTheme()} }

// Color returns the app palette and delegates unspecified colors to Fyne.
func (t *comicTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if value, ok := comicColors[name]; ok {
		return value
	}
	return t.base.Color(name, theme.VariantDark)
}

// Font uses a bundled condensed face for bold headings and the system font elsewhere.
func (t *comicTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Bold && !style.Monospace {
		return condensedFont
	}
	return t.base.Font(style)
}

// Icon delegates icon selection to the standard Fyne theme.
func (t *comicTheme) Icon(name fyne.ThemeIconName) fyne.Resource { return t.base.Icon(name) }

// Size returns compact control spacing while preserving standard Fyne sizing elsewhere.
func (t *comicTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		return comicButtonInnerPadding
	}
	return t.base.Size(name)
}

// comicPalette maps Fyne semantic colors to the desktop's high contrast palette.
func comicPalette() map[fyne.ThemeColorName]color.Color {
	return map[fyne.ThemeColorName]color.Color{
		theme.ColorNameBackground: comicInk, theme.ColorNameForeground: comicPaper,
		theme.ColorNamePrimary: comicPrimary, theme.ColorNameFocus: comicMagenta,
		theme.ColorNameHover: comicRaised, theme.ColorNamePressed: comicPanelSurface,
		theme.ColorNameButton: comicRaised, theme.ColorNameInputBackground: comicPanelSurface,
		theme.ColorNameInputBorder: comicMuted, theme.ColorNameHeaderBackground: comicPanelSurface,
		theme.ColorNameMenuBackground: comicPanelSurface, theme.ColorNameOverlayBackground: comicPanelSurface,
		theme.ColorNamePlaceHolder: comicMuted, theme.ColorNameSeparator: comicMuted,
		theme.ColorNameInnerWindowBorder: comicMuted, theme.ColorNameSelection: comicCyan,
		theme.ColorNameSuccess: comicGreen, theme.ColorNameWarning: comicAmber,
		theme.ColorNameError: comicError, theme.ColorNameHyperlink: comicCyan,
		theme.ColorNameForegroundOnPrimary: comicPaper, theme.ColorNameForegroundOnSuccess: comicPaper,
		theme.ColorNameForegroundOnWarning: comicPaper, theme.ColorNameForegroundOnError: comicPaper,
	}
}
