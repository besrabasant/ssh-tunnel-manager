// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tray

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"github.com/besrabasant/ssh-tunnel-manager/client/desktopctl"
	"github.com/besrabasant/ssh-tunnel-manager/client/tui"
	"github.com/gogpu/systray"
)

const (
	applicationTitle = "SSH Tunnel Manager"
	iconSize         = 32
	iconRadius       = 12
	bytesPerMiB      = 1024 * 1024
	unknownDaemon    = "Daemon unavailable"
)

var (
	iconInactive = color.RGBA{R: 115, G: 125, B: 140, A: 255}
	iconActive   = color.RGBA{R: 45, G: 190, B: 95, A: 255}
	iconOutline  = color.RGBA{R: 30, G: 38, B: 48, A: 255}
)

func buildMenu(active []tui.Active, err error, refresh chan<- struct{}, indicator *systray.SystemTray) *systray.Menu {
	menu := systray.NewMenu()
	addMenuStatus(menu, active, err)
	menu.AddSeparator()
	menu.Add("Refresh", func() { requestRefresh(refresh) })
	menu.Add(desktopMenuLabel(), func() { toggleDesktopUI(indicator, refresh) })
	menu.Add("Quit", func() { quitTray(indicator) })
	return menu
}

// desktopMenuLabel selects the action based on the app's current visibility.
func desktopMenuLabel() string {
	visible, err := desktopctl.Visible()
	if err == nil && visible {
		return "Hide UI"
	}
	return "Show UI"
}

// toggleDesktopUI performs the action shown in the single tray menu entry.
func toggleDesktopUI(indicator *systray.SystemTray, refresh chan<- struct{}) {
	visible, err := desktopctl.Visible()
	if err != nil || !visible {
		err = desktopctl.ShowOrLaunch()
	} else {
		err = desktopctl.Send(desktopctl.ActionHide)
	}
	reportDesktopError(indicator, err)
	requestRefresh(refresh)
}

func reportDesktopError(indicator *systray.SystemTray, err error) {
	if err != nil {
		indicator.SetTooltip(applicationTitle + ": " + err.Error())
	}
}

func addMenuStatus(menu *systray.Menu, active []tui.Active, err error) {
	if err != nil {
		addDisabled(menu, unknownDaemon)
		return
	}
	if len(active) == 0 {
		addDisabled(menu, "No active tunnels")
		return
	}
	addDisabled(menu, fmt.Sprintf("%d active tunnels", len(active)))
	for _, tunnel := range active {
		addDisabled(menu, formatTunnel(tunnel))
	}
}

func addDisabled(menu *systray.Menu, label string) {
	menu.Add(label, func() {}).SetDisabled(true)
}

func formatTunnel(tunnel tui.Active) string {
	return fmt.Sprintf("%s :%d  %d open  ↑%s ↓%s", tunnel.Name, tunnel.LocalPort,
		tunnel.OpenConnections, formatBytes(tunnel.BytesSent), formatBytes(tunnel.BytesReceived))
}

func formatTooltip(active []tui.Active, err error) string {
	if err != nil {
		return applicationTitle + ": " + unknownDaemon
	}
	connections, sent, received := sumMetrics(active)
	return fmt.Sprintf("%s: %d tunnels · %d connections · ↑%s ↓%s", applicationTitle,
		len(active), connections, formatBytes(sent), formatBytes(received))
}

func sumMetrics(active []tui.Active) (int, uint64, uint64) {
	var connections int
	var sent, received uint64
	for _, tunnel := range active {
		connections += tunnel.OpenConnections
		sent += tunnel.BytesSent
		received += tunnel.BytesReceived
	}
	return connections, sent, received
}

func formatBytes(value uint64) string {
	return fmt.Sprintf("%.1f MiB", float64(value)/bytesPerMiB)
}

func statusIcon(active bool) []byte {
	imageData := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	paintStatusCircle(imageData, active)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, imageData); err != nil {
		return nil
	}
	return encoded.Bytes()
}

func paintStatusCircle(canvas *image.RGBA, active bool) {
	fill := iconInactive
	if active {
		fill = iconActive
	}
	center := float64(iconSize-1) / 2
	for y := range iconSize {
		for x := range iconSize {
			paintIconPixel(canvas, x, y, center, fill)
		}
	}
}

func paintIconPixel(canvas *image.RGBA, x, y int, center float64, fill color.RGBA) {
	dx, dy := float64(x)-center, float64(y)-center
	distance := math.Sqrt(dx*dx + dy*dy)
	if distance <= iconRadius {
		pixel := fill
		if distance >= iconRadius-2 {
			pixel = iconOutline
		}
		canvas.SetRGBA(x, y, pixel)
	}
}

func requestRefresh(refresh chan<- struct{}) {
	select {
	case refresh <- struct{}{}:
	default:
	}
}

func quitTray(indicator *systray.SystemTray) {
	indicator.Remove()
	os.Exit(0)
}
