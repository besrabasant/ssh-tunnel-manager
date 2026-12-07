// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	// activityRefreshProfiles identifies a user-requested profile refresh.
	activityRefreshProfiles = "Refreshing profiles…"
	// activityStartTunnel identifies a tunnel start operation.
	activityStartTunnel = "Starting tunnel…"
	// activityStopTunnel identifies a tunnel stop operation.
	activityStopTunnel = "Stopping tunnel…"
	// activityTrustHost identifies persistence of a newly approved host key.
	activityTrustHost = "Saving trusted host…"
	// activityDeleteProfile identifies profile deletion.
	activityDeleteProfile = "Deleting profile…"
	// activitySaveProfile identifies profile creation or update.
	activitySaveProfile = "Saving profile…"
)

// activityIndicator shows the latest running task beside the dashboard status.
type activityIndicator struct {
	mu sync.Mutex // protects active operations and their display order
	// nextID provides a stable order when several actions overlap.
	nextID uint64
	// pending maps each active operation to its status label.
	pending  map[uint64]string
	progress *widget.ProgressBarInfinite
	label    *widget.Label
}

// newActivityIndicator creates a hidden progress bar and task label.
func newActivityIndicator() *activityIndicator {
	progress := widget.NewProgressBarInfinite()
	progress.Hide()
	label := widget.NewLabel("")
	label.Hide()
	return &activityIndicator{pending: make(map[uint64]string), progress: progress, label: label}
}

// view returns the compact progress indicator used in the dashboard toolbar.
func (a *activityIndicator) view() fyne.CanvasObject {
	return container.NewHBox(a.progress, a.label)
}

// start displays a spinner and returns a callback that ends this activity.
func (a *activityIndicator) start(message string) func() {
	a.mu.Lock()
	a.nextID++
	id := a.nextID
	a.pending[id] = message
	current := a.latestLocked()
	a.mu.Unlock()
	fyne.Do(func() { a.update(current, true) })
	return func() { a.finish(id) }
}

// finish removes an operation and updates the spinner to the latest remaining one.
func (a *activityIndicator) finish(id uint64) {
	a.mu.Lock()
	delete(a.pending, id)
	current, running := a.latestLocked(), len(a.pending) > 0
	a.mu.Unlock()
	fyne.Do(func() { a.update(current, running) })
}

// latestLocked returns the newest operation label while the mutex is held.
func (a *activityIndicator) latestLocked() string {
	var latestID uint64
	var message string
	for id, current := range a.pending {
		if id > latestID {
			latestID, message = id, current
		}
	}
	return message
}

// update renders the progress bar and message on the Fyne event loop.
func (a *activityIndicator) update(message string, running bool) {
	if !running {
		a.progress.Stop()
		a.progress.Hide()
		a.label.Hide()
		return
	}
	a.label.SetText(message)
	a.progress.Show()
	a.progress.Start()
	a.label.Show()
}
