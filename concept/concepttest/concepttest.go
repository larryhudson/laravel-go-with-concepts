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

// Composed checks every included spec, and that each synchronization joins
// actions of included concepts and listens to an event from the concept
// whose action triggers it.
func Composed(t *testing.T, app concept.App) {
	t.Helper()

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

// Independent fails when a package under app/concepts imports another
// concept package. Only the composition may know about several concepts.
func Independent(t *testing.T) {
	t.Helper()

	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, "app/concepts/...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}

	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		pkg, imports := fields[0], fields[1:]

		for _, imported := range imports {
			if strings.HasPrefix(imported, "app/concepts/") && conceptOf(imported) != conceptOf(pkg) {
				t.Errorf("%s imports %s: concepts must stay freestanding", pkg, imported)
			}
		}
	}
}

func conceptOf(path string) string {
	return strings.SplitN(strings.TrimPrefix(path, "app/concepts/"), "/", 2)[0]
}
