package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// scaledTheme wraps a base theme and scales all font sizes by 1.1x
type scaledTheme struct {
	base fyne.Theme
}

// NewScaledTheme creates a new theme that scales fonts by 1.1x
func NewScaledTheme() fyne.Theme {
	return &scaledTheme{
		base: theme.DefaultTheme(),
	}
}

func (t *scaledTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return t.base.Color(name, variant)
}

func (t *scaledTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *scaledTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	baseSize := t.base.Size(name)

	// Scale font-related sizes by 1.3x
	switch name {
	case theme.SizeNameText,
		theme.SizeNameCaptionText,
		theme.SizeNameInlineIcon,
		theme.SizeNameHeadingText,
		theme.SizeNameLineSpacing:
		return baseSize * 1.3
	default:
		return baseSize
	}
}
