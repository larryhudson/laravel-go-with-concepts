// Package download describes the Download concept. Its state and actions
// live on the device, in public/sw.js; the server only tells the device
// what the list holds, at /downloads.
package download

import (
	_ "embed"

	"app/concept"
)

//go:embed JOURNAL.md
var journal string

var Spec = concept.Spec{
	Name:    "Download",
	Types:   []string{"Item"},
	Purpose: "Read and listen without a connection.",
	State: `saved: set Item       -- on this device
on: bool              -- whether this device keeps the list`,
	Actions: []concept.Action{
		{Device: "save", Summary: "Keeps your whole list on this device, with its finished narrations."},
		{Device: "remove", Summary: "Deletes the offline copy from this device."},
	},
	Principles: []concept.Principle{
		{ID: "offline", Says: "After you save your list offline, its articles open, with their finished narrations, even with no connection."},
		{ID: "current", Says: "While your list is saved offline, this device catches up with new links, removed links and finished narrations whenever the app is open and online."},
	},
	Journal: journal,
}
