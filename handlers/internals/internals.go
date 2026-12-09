// Package internals renders the developer guide: every concept and
// mechanism, with the detail a maintainer needs and the reasons behind it.
package internals

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/concept"
	"app/models"
	"app/syncs"
)

// InternalsPage is the developer guide.
type InternalsPage struct {
	App        string           `json:"app"`
	Concepts   []InternalsEntry `json:"concepts"`
	Mechanisms []InternalsEntry `json:"mechanisms"`
	// Syncs are every synchronization, in Jackson's notation.
	Syncs []InternalsSync `json:"syncs"`
}

func (InternalsPage) Component() string { return "Internals" }

// InternalsEntry is one concept or mechanism as a developer reads it.
type InternalsEntry struct {
	Key        string               `json:"key"`
	Name       string               `json:"name"`
	Package    string               `json:"package"`
	Types      []string             `json:"types"`
	Purpose    string               `json:"purpose"`
	State      string               `json:"state"`
	Actions    []InternalsAction    `json:"actions"`
	Principles []InternalsPrinciple `json:"principles"`
	// Uses are the mechanisms a concept relies on; UsedBy are the concepts
	// that rely on a mechanism.
	Uses    []string `json:"uses"`
	UsedBy  []string `json:"usedBy"`
	Journal string   `json:"journal"`
}

type InternalsAction struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Summary string `json:"summary"`
}

type InternalsPrinciple struct {
	ID   string `json:"id"`
	Says string `json:"says"`
	// Test is the command that runs this principle's scenario.
	Test string `json:"test"`
}

type InternalsSync struct {
	Notation string `json:"notation"`
	Says     string `json:"says"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewInternals()); err != nil {
		return web.Fail(err)
	}

	page := InternalsPage{App: syncs.App.Name}
	for _, spec := range syncs.App.Include {
		page.Concepts = append(page.Concepts, describe(spec, "concepts"))
	}
	for _, spec := range syncs.App.Mechanisms {
		entry := describe(spec, "mechanisms")
		for _, user := range syncs.App.Include {
			for _, used := range user.Uses {
				if used.Key() == spec.Key() {
					entry.UsedBy = append(entry.UsedBy, user.Name)
				}
			}
		}
		page.Mechanisms = append(page.Mechanisms, entry)
	}
	for _, sync := range syncs.App.Syncs {
		page.Syncs = append(page.Syncs, InternalsSync{Notation: notation(sync), Says: sync.Says})
	}

	return inertia.RenderPage(page)
}

func describe(spec concept.Spec, layer string) InternalsEntry {
	pkg := layer + "/" + spec.Key()
	entry := InternalsEntry{
		Key:     spec.Key(),
		Name:    spec.Name,
		Package: pkg,
		Types:   spec.Types,
		Purpose: spec.Purpose,
		State:   spec.State,
		Journal: spec.Journal,
	}

	for _, action := range spec.Actions {
		code := "on the device"
		if action.Func != nil {
			_, code = concept.FuncPath(action.Func)
			code = spec.Key() + "." + code
		}
		entry.Actions = append(entry.Actions, InternalsAction{Name: action.Name(), Code: code, Summary: action.Summary})
	}
	for _, p := range spec.Principles {
		entry.Principles = append(entry.Principles, InternalsPrinciple{
			ID:   p.ID,
			Says: p.Says,
			Test: "go test ./" + pkg + " -run TestPrinciples/" + p.ID,
		})
	}
	for _, used := range spec.Uses {
		entry.Uses = append(entry.Uses, used.Name)
	}

	return entry
}

func notation(sync concept.Sync) string {
	then := make([]string, len(sync.Then))
	for i, fn := range sync.Then {
		then[i] = concept.ActionName(fn)
	}

	return "sync " + concept.ActionName(sync.When) + " → " + strings.Join(then, ", ")
}
