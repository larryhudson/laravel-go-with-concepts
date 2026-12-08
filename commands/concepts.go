package commands

import (
	"context"
	"strings"

	"go.laravel.com/console"

	"app/concept"
	"app/syncs"
)

// Concepts prints the app's concepts and synchronizations in Jackson's notation.
type Concepts struct{}

func (*Concepts) Name() string        { return "concepts" }
func (*Concepts) Description() string { return "Print the app's concepts and synchronizations" }

func (*Concepts) Run(ctx context.Context, c *console.Console) error {
	c.Line(describeApp(syncs.App))

	return nil
}

func describeApp(app concept.App) string {
	var out strings.Builder

	for _, spec := range app.Include {
		out.WriteString("concept " + spec.Key())
		if len(spec.Types) > 0 {
			out.WriteString(" [" + strings.Join(spec.Types, ", ") + "]")
		}
		out.WriteString("\npurpose\n  " + spec.Purpose + "\nstate\n")
		for line := range strings.Lines(spec.State) {
			out.WriteString("  " + strings.TrimRight(line, "\n") + "\n")
		}
		out.WriteString("actions\n")
		for _, action := range spec.Actions {
			where := ""
			if action.Func == nil {
				where = " (on device)"
			}
			out.WriteString("  " + action.Name() + where + "  -- " + action.Summary + "\n")
		}
		out.WriteString("operational principle\n")
		for _, p := range spec.Principles {
			out.WriteString("  " + p.ID + ": " + p.Says + "\n")
		}
		out.WriteString("\n")
	}

	out.WriteString("app " + app.Name + "\ninclude\n")
	for _, spec := range app.Include {
		out.WriteString("  " + spec.Key() + "\n")
	}
	for _, sync := range app.Syncs {
		then := make([]string, len(sync.Then))
		for i, fn := range sync.Then {
			then[i] = concept.ActionName(fn)
		}
		out.WriteString("sync " + concept.ActionName(sync.When) + "\n  " + strings.Join(then, ", ") + "\n  -- " + sync.Says + "\n")
	}

	return strings.TrimRight(out.String(), "\n")
}
