package commands

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"go.laravel.com/console"
	"tygor.dev/tygorgen"

	"app/concept"
	"app/handlers/bookmarks"
	"app/handlers/guide"
	"app/handlers/internals"
	"app/syncs"
)

// GeneratedTypes is where the TypeScript types for what pages receive are
// written, relative to the project root.
const GeneratedTypes = "resources/js/types/generated.ts"

// Types writes the TypeScript types for every page's props, generated from
// the Go structs the handlers render, and each concept's actions from the
// specs, so the frontend can't drift from the backend.
type Types struct{}

func (*Types) Name() string { return "types" }
func (*Types) Description() string {
	return "Write " + GeneratedTypes + " from the Go page props and concept specs"
}

func (*Types) Run(ctx context.Context, c *console.Console) error {
	ts, err := TypeScript()
	if err != nil {
		return err
	}
	if err := os.WriteFile(GeneratedTypes, ts, 0o644); err != nil {
		return err
	}
	c.Line("Wrote " + GeneratedTypes)

	return nil
}

// TypeScript returns the contents of GeneratedTypes.
func TypeScript() ([]byte, error) {
	result, err := tygorgen.FromTypes(bookmarks.IndexPage{}, bookmarks.ShowPage{}, guide.GuidePage{}, internals.InternalsPage{}).
		Packages("app/handlers/bookmarks", "app/handlers/guide", "app/handlers/internals", "app/concepts/bookmark", "app/concepts/reader",
			"app/concepts/progress", "app/concepts/narration", "app/mechanisms/speech").
		SingleFile().
		OptionalType("null").
		TypeMapping("time.Time", "string").
		TypeMapping("*time.Time", "string | null").
		Generate()
	if err != nil {
		return nil, err
	}
	if len(result.Files) != 1 {
		return nil, fmt.Errorf("types: expected one generated file, got %d", len(result.Files))
	}

	var out bytes.Buffer
	out.Write(result.Files[0].Content)
	out.WriteString(actions(syncs.App))

	return out.Bytes(), nil
}

// actions lists each concept's actions, and which of them synchronizations
// perform, so a concept's gestures can be checked against its spec.
func actions(app concept.App) string {
	var performed []string
	for _, sync := range app.Syncs {
		for _, fn := range sync.Then {
			performed = append(performed, concept.ActionName(fn))
		}
	}

	var out bytes.Buffer
	out.WriteString("\n// Each concept's actions, from its spec, and the ones a synchronization\n")
	out.WriteString("// performs. Every other action needs a gesture.\n")
	out.WriteString("export const concepts = {\n")
	for _, spec := range app.Include {
		var all, bySync []string
		for _, action := range spec.Actions {
			name := fmt.Sprintf("%q", action.Name())
			all = append(all, name)
			if action.Func != nil && slices.Contains(performed, concept.ActionName(action.Func)) {
				bySync = append(bySync, name)
			}
		}
		fmt.Fprintf(&out, "  %s: { actions: [%s], bySync: [%s] },\n", spec.Key(), strings.Join(all, ", "), strings.Join(bySync, ", "))
	}
	out.WriteString("} as const;\n\n")
	out.WriteString(`// Gestures maps each of a concept's actions to how it looks in the app. An
// action no synchronization performs must have one; a gesture for an action
// the spec doesn't have is an error.
type Actions<K extends keyof typeof concepts> = (typeof concepts)[K]['actions'][number];
type BySync<K extends keyof typeof concepts> = (typeof concepts)[K]['bySync'][number];
export type Gestures<K extends keyof typeof concepts> = Record<Exclude<Actions<K>, BySync<K>>, Gesture> &
    Partial<Record<BySync<K>, Gesture>>;

// A gesture draws an action's control for the guide, from the example.
export type Gesture = (example: Example) => import('react').ReactNode;
`)

	return out.String()
}
