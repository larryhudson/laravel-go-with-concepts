// Package concepttest checks that concept specs agree with the code and
// tests they describe.
package concepttest

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"app/concept"
)

// Principles runs one scenario per operational principle, and fails when a
// principle has no scenario or a scenario names no principle.
func Principles(t *testing.T, spec concept.Spec, scenarios map[string]func(*testing.T)) {
	t.Helper()

	for _, principle := range spec.Principles {
		scenario, ok := scenarios[principle.ID]
		if !ok {
			t.Errorf("%s: principle %q has no scenario test", spec.Name, principle.ID)

			continue
		}

		t.Run(principle.ID, scenario)
	}

	for id := range scenarios {
		if !slices.ContainsFunc(spec.Principles, func(p concept.Principle) bool { return p.ID == id }) {
			t.Errorf("%s: scenario %q matches no principle", spec.Name, id)
		}
	}
}

// WellFormed checks that the spec has everything Jackson's definition asks
// for, and that its actions all live in the concept's own package.
func WellFormed(t *testing.T, spec concept.Spec) {
	t.Helper()

	if spec.Name == "" || spec.Purpose == "" || spec.State == "" {
		t.Errorf("%q: a concept needs a name, a purpose and a state", spec.Name)
	}
	if len(spec.Actions) == 0 {
		t.Errorf("%s: a concept needs actions", spec.Name)
	}
	if len(spec.Principles) == 0 {
		t.Errorf("%s: a concept needs an operational principle", spec.Name)
	} else if main := strings.TrimSuffix(spec.Principles[0].Says, "."); strings.ContainsAny(main, ".?!") {
		t.Errorf("%s: the main principle, %q, is shown on its own in the guide, so it must be one sentence", spec.Name, spec.Principles[0].ID)
	}
	if strings.TrimSpace(spec.Journal) == "" {
		t.Errorf("%s: embed the package's JOURNAL.md as the spec's Journal", spec.Name)
	}

	for _, action := range spec.Actions {
		if action.Summary == "" {
			t.Errorf("%s: action %s needs a summary", spec.Name, action.Name())
		}
		if action.Func == nil {
			if action.Device == "" {
				t.Errorf("%s: an action needs a Go function, or a Device name when it runs on the device", spec.Name)
			}

			continue
		}
		if path, _ := concept.FuncPath(action.Func); !strings.HasSuffix(path, "/"+spec.Key()) {
			t.Errorf("%s: action %s is defined outside the concept, in %s", spec.Name, action.Name(), path)
		}
	}
}

// Composed checks every included concept and mechanism, and that each
// synchronization joins actions of included concepts (never mechanisms) and
// listens to an event from the concept whose action triggers it.
func Composed(t *testing.T, app concept.App) {
	t.Helper()

	for _, spec := range app.Mechanisms {
		WellFormed(t, spec)
	}

	actions := map[string]bool{}
	for _, spec := range app.Include {
		WellFormed(t, spec)

		for _, action := range spec.Actions {
			if action.Func != nil {
				actions[concept.ActionName(action.Func)] = true
			}
		}
	}

	for _, sync := range app.Syncs {
		when := concept.ActionName(sync.When)
		if sync.Says == "" {
			t.Errorf("sync on %s needs a sentence for the guide", when)
		}

		for _, fn := range append([]any{sync.When}, sync.Then...) {
			if name := concept.ActionName(fn); !actions[name] {
				t.Errorf("sync on %s names %s, which no included concept lists as an action", when, name)
			}
		}

		whenPath, _ := concept.FuncPath(sync.When)
		if sync.Event == nil || sync.Event.PkgPath() != whenPath {
			t.Errorf("sync on %s listens to %v, which %s does not dispatch", when, sync.Event, whenPath)
		}
	}
}

// Independent checks the layers. A concept never imports another concept,
// and a mechanism never imports a concept or another mechanism; only the
// composition may know about several concepts. Each spec's Uses must list
// exactly the mechanisms its package imports.
func Independent(t *testing.T, app concept.App) {
	t.Helper()

	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, "app/concepts/...", "app/mechanisms/...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}

	imported := map[string][]string{}
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		pkg, imports := fields[0], fields[1:]

		for _, dep := range imports {
			layer, unit := split(dep)
			ownLayer, own := split(pkg)
			switch {
			case layer == "" || unit == own && layer == ownLayer:
				continue
			case ownLayer == "mechanisms":
				t.Errorf("%s imports %s: mechanisms must stay freestanding and know nothing of concepts", pkg, dep)
			case layer == "concepts":
				t.Errorf("%s imports %s: concepts must stay freestanding", pkg, dep)
			default:
				imported[pkg] = append(imported[pkg], dep)
			}
		}
	}

	for _, spec := range app.Include {
		pkg := "app/concepts/" + spec.Key()
		var uses []string
		for _, mechanism := range spec.Uses {
			uses = append(uses, "app/mechanisms/"+mechanism.Key())
		}
		slices.Sort(uses)
		got := slices.Compact(slices.Sorted(slices.Values(imported[pkg])))
		if !slices.Equal(uses, got) {
			t.Errorf("%s: Uses lists %v, but the package imports %v", spec.Name, uses, got)
		}
	}
}

// split returns the layer (concepts or mechanisms) and unit a package
// belongs to, or empty strings for any other package.
func split(path string) (layer, unit string) {
	for _, layer := range []string{"concepts", "mechanisms"} {
		if rest, ok := strings.CutPrefix(path, "app/"+layer+"/"); ok {
			return layer, strings.SplitN(rest, "/", 2)[0]
		}
	}

	return "", ""
}
