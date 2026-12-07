// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// coloredAction renders a compact, keyboard-focusable text action with a semantic tint.
type coloredAction struct {
	widget.BaseWidget
	label   string
	icon    fyne.Resource
	tint    color.Color
	tapped  func()
	focused bool
	hovered bool
}

// newColoredAction creates a colored action using a Fyne semantic icon tint.
func newColoredAction(label string, icon fyne.Resource, tintName fyne.ThemeColorName, tapped func()) *coloredAction {
	action := &coloredAction{label: label, icon: theme.NewColoredResource(icon, tintName), tint: comicColors[tintName], tapped: tapped}
	action.ExtendBaseWidget(action)
	return action
}

// CreateRenderer builds the colored icon and label with an outline for focus and hover.
func (a *coloredAction) CreateRenderer() fyne.WidgetRenderer {
	return newColoredActionRenderer(a)
}

// MinSize reserves a compact but comfortable keyboard and pointer target.
func (a *coloredAction) MinSize() fyne.Size {
	return fyne.NewSize(comicActionButtonWidth, comicButtonHeight)
}

// Focusable allows keyboard navigation to reach the action.
func (a *coloredAction) Focusable() bool { return true }

// Tapped activates the action when the pointer selects it.
func (a *coloredAction) Tapped(*fyne.PointEvent) { a.activate() }

// TypedKey activates the action with Space or Enter when focused.
func (a *coloredAction) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeySpace || event.Name == fyne.KeyReturn {
		a.activate()
	}
}

// FocusGained makes keyboard focus visible on the action.
func (a *coloredAction) FocusGained() { a.focused = true; a.Refresh() }

// FocusLost removes the keyboard focus decoration.
func (a *coloredAction) FocusLost() { a.focused = false; a.Refresh() }

// MouseIn highlights the action while the pointer is over it.
func (a *coloredAction) MouseIn(*desktop.MouseEvent) { a.hovered = true; a.Refresh() }

// MouseMoved leaves hover tracking to MouseIn and MouseOut.
func (a *coloredAction) MouseMoved(*desktop.MouseEvent) {}

// MouseOut clears the pointer hover decoration.
func (a *coloredAction) MouseOut() { a.hovered = false; a.Refresh() }

// Cursor selects the standard pointer cursor for the action.
func (a *coloredAction) Cursor() desktop.Cursor { return desktop.PointerCursor }

// AccessibilityLabel exposes the action text to assistive technology.
func (a *coloredAction) AccessibilityLabel() string { return a.label }

// AccessibilityRole identifies the action as a button to assistive technology.
func (a *coloredAction) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (a *coloredAction) activate() {
	if a.tapped != nil {
		a.tapped()
	}
}

type coloredActionRenderer struct {
	action     *coloredAction
	root       *fyne.Container
	background *canvas.Rectangle
}

func newColoredActionRenderer(action *coloredAction) fyne.WidgetRenderer {
	background := canvas.NewRectangle(color.Transparent)
	background.StrokeWidth = actionFocusStrokeWidth
	icon := canvas.NewImageFromResource(action.icon)
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSquareSize(actionIconSize))
	label := canvas.NewText(action.label, action.tint)
	label.TextStyle = fyne.TextStyle{Bold: true}
	content := container.NewCenter(container.NewHBox(icon, label))
	root := container.NewStack(background, content)
	return &coloredActionRenderer{action: action, root: root, background: background}
}

func (r *coloredActionRenderer) Layout(size fyne.Size) { r.root.Resize(size) }
func (r *coloredActionRenderer) MinSize() fyne.Size {
	return fyne.NewSize(comicActionButtonWidth, comicButtonHeight)
}
func (r *coloredActionRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.root} }
func (r *coloredActionRenderer) Destroy()                     {}

func (r *coloredActionRenderer) Refresh() {
	r.background.FillColor, r.background.StrokeColor = color.Transparent, color.Transparent
	if r.action.hovered || r.action.focused {
		r.background.FillColor, r.background.StrokeColor = comicRaised, comicCyan
	}
	if r.action.focused {
		r.background.StrokeColor = comicMagenta
	}
	r.background.Refresh()
	r.root.Refresh()
}
