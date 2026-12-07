// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	comicHeaderRule          = 5  // comicHeaderRule is the cyan masthead rule width.
	toolbarRuleHeight        = 2  // toolbarRuleHeight keeps the dashboard accent hairline-thin.
	emptyStateRuleWidth      = 4  // emptyStateRuleWidth marks the empty workflow edge.
	profileStatusStripeWidth = 3  // profileStatusStripeWidth marks running rows only.
	profileRowGap            = 10 // profileRowGap separates open rows without panel borders.
	headlineRegistration     = 2  // headlineRegistration offsets only the decorative print layer.
)

// comicHeader draws a halftone banner with a small registration shift on its title.
func comicHeader() fyne.CanvasObject {
	background := canvas.NewRectangle(comicInk)
	background.SetMinSize(fyne.NewSize(0, comicHeaderHeight))
	pattern := canvas.NewRasterWithPixels(comicHalftonePixel)
	pattern.SetMinSize(fyne.NewSize(0, comicHeaderHeight))
	title := canvas.NewText("SSH TUNNEL MANAGER", comicPaper)
	title.TextSize, title.TextStyle = comicHeaderTitleSize, fyne.TextStyle{Bold: true}
	registration := canvas.NewText("SSH TUNNEL MANAGER", comicMagenta)
	registration.TextSize, registration.TextStyle = comicHeaderTitleSize, fyne.TextStyle{Bold: true}
	subtitle := canvas.NewText("TUNNEL CONTROL  /  PROFILE DASHBOARD", comicMuted)
	return container.NewStack(background, pattern, headerContent(title, registration, subtitle))
}

// headerContent aligns banner typography and its cyan registration rule.
func headerContent(title, registration, subtitle *canvas.Text) fyne.CanvasObject {
	headline := container.New(&registrationLayout{}, registration, title)
	text := container.NewVBox(headline, subtitle)
	rule := canvas.NewRectangle(comicCyan)
	rule.SetMinSize(fyne.NewSize(comicHeaderRule, 0))
	return container.NewBorder(nil, nil, rule, nil, container.NewPadded(text))
}

// registrationLayout offsets a decorative color layer while keeping the title sharp.
type registrationLayout struct{}

// Layout applies a subtle static print registration offset to a two-layer headline.
func (registrationLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 2 {
		return
	}
	objects[0].Move(fyne.NewPos(headlineRegistration, headlineRegistration))
	objects[0].Resize(size)
	objects[1].Move(fyne.NewPos(0, 0))
	objects[1].Resize(size)
}

// MinSize returns the larger headline layer size.
func (registrationLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		size = size.Max(object.MinSize())
	}
	return size.Add(fyne.NewSize(headlineRegistration, headlineRegistration))
}

// comicHalftonePixel adds low-contrast dots to decorative surfaces only.
func comicHalftonePixel(x, y, _, _ int) color.Color {
	if x%comicDotSpacing < comicDotSize && y%comicDotSpacing < comicDotSize {
		return comicHalftone
	}
	return color.NRGBA{}
}
