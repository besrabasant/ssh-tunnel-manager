// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/lithammer/fuzzysearch/fuzzy"
)

// filteredEntries returns case-insensitive fuzzy matches ordered by relevance.
func (p *keyFilePickerModel) filteredEntries() []os.DirEntry {
	if p.query == "" {
		return p.entries
	}
	names := pickerEntryNames(p.entries)
	ranks := fuzzy.RankFindFold(p.query, names)
	sort.SliceStable(ranks, func(i, j int) bool { return ranks[i].Distance < ranks[j].Distance })
	return rankedPickerEntries(p.entries, ranks)
}

// pickerEntryNames extracts entry names while preserving their source indices.
func pickerEntryNames(entries []os.DirEntry) []string {
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

// rankedPickerEntries maps fuzzy ranking results back to directory entries.
func rankedPickerEntries(entries []os.DirEntry, ranks fuzzy.Ranks) []os.DirEntry {
	matched := make([]os.DirEntry, 0, len(ranks))
	for _, rank := range ranks {
		matched = append(matched, entries[rank.OriginalIndex])
	}
	return matched
}

// View renders search results and keeps the selection visible within the viewport.
func (p *keyFilePickerModel) View() string {
	entries := p.filteredEntries()
	if p.err != nil {
		return errorStyle.Render("Cannot read directory: " + p.err.Error())
	}
	return strings.Join(p.visibleEntryLines(entries), "\n")
}

// visibleEntryLines renders the viewport around the selected fuzzy result.
func (p *keyFilePickerModel) visibleEntryLines(entries []os.DirEntry) []string {
	if len(entries) == 0 {
		return []string{labelStyle.Render("No matching files or directories")}
	}
	start := max(firstPickerSelection, p.selected-p.height/2)
	end := min(len(entries), start+p.height)
	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		lines = append(lines, p.entryLine(entries[i], i == p.selected))
	}
	return lines
}

// entryLine formats one file or directory, highlighting the selected row.
func (p *keyFilePickerModel) entryLine(entry os.DirEntry, selected bool) string {
	name := entry.Name()
	if pickerEntryIsDir(filepath.Join(p.directory, name), entry) {
		name += string(os.PathSeparator)
	}
	if selected {
		return titleStyle.Render("> " + name)
	}
	return name
}

// keyFilePickerView renders the directory, fuzzy query, entries, and controls.
func keyFilePickerView(picker *keyFilePickerModel) string {
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("Select private key file"),
		labelStyle.Render(picker.directory), pickerSearchLabel(picker.query),
		borderStyle.Render(picker.View()), pickerHelpLabel())
}

// pickerSearchLabel shows the active query or the typing hint.
func pickerSearchLabel(query string) string {
	if query == "" {
		query = "type to fuzzy search"
	}
	return labelStyle.Render("Search: " + query + "▌")
}

// pickerHelpLabel documents search, navigation, selection, and cancellation keys.
func pickerHelpLabel() string {
	return labelStyle.Render("↑/↓ select  Enter open/select  ←/Backspace parent  Ctrl+U clear  Esc cancel")
}
