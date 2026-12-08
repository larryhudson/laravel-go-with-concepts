package guide

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/concept"
	"app/syncs"
)

type Concept struct {
	Key        string   `json:"key"`
	Name       string   `json:"name"`
	Purpose    string   `json:"purpose"`
	Principles []string `json:"principles"`
	Actions    []Action `json:"actions"`
	WorksWith  []string `json:"worksWith"`
}

type Action struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

// Show renders the user guide straight from the concept specs, in
// dependence order, so it can't drift from what the app does.
func Show(r *web.Request) *web.Response {
	concepts := make([]Concept, len(syncs.App.Include))
	for i, spec := range syncs.App.Include {
		concepts[i] = describe(spec)
	}

	return inertia.Render("Guide", inertia.Props{"app": syncs.App.Name, "concepts": concepts})
}

func describe(spec concept.Spec) Concept {
	c := Concept{Key: spec.Key(), Name: spec.Name, Purpose: spec.Purpose}

	for _, p := range spec.Principles {
		c.Principles = append(c.Principles, p.Says)
	}
	for _, a := range spec.Actions {
		c.Actions = append(c.Actions, Action{Name: a.Name(), Summary: a.Summary})
	}
	for _, sync := range syncs.App.SyncsFor(spec) {
		c.WorksWith = append(c.WorksWith, sync.Says)
	}

	return c
}
