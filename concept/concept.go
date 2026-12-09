// Package concept describes an application as Daniel Jackson's concepts
// and the synchronizations that compose them, in Go values that sit next to
// the code they describe.
package concept

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"unicode"

	laravel "go.laravel.com"
)

// Spec defines one concept: a freestanding, user-facing unit of
// functionality with its own purpose, state and actions. The same shape
// defines a mechanism, a concept whose users are other code: it does work
// behind the scenes for concepts, and the user guide never shows it.
//
// Uses lists the mechanisms a concept relies on, and Journal is the
// package's JOURNAL.md, embedded so the developer guide can show why the
// concept is designed as it is. The first principle is the main one: the
// user guide shows it alone, so it's a single sentence.
type Spec struct {
	Name       string
	Types      []string
	Purpose    string
	State      string
	Actions    []Action
	Principles []Principle
	Uses       []Spec
	Journal    string
}

// Action is a state change the user (or a synchronization) can cause.
// Func is the Go function that performs it, so renaming or removing the
// function breaks the build until the spec changes too. An action that runs
// on the user's device, such as in the service worker, has no Go function:
// Device names it instead, and synchronizations can't refer to it.
type Action struct {
	Func    any
	Device  string
	Summary string
}

// Principle is an operational principle: an archetypal scenario showing how
// the actions fulfil the purpose. Each one must have a scenario test.
type Principle struct {
	ID   string
	Says string
}

// Sync ties concepts together: when one concept's action happens, the
// actions in Then happen too. When and Then hold the action functions
// themselves, Event is the event the When action dispatches, and Listener
// is the event listener that does the work. Build one with On or OnQueued.
type Sync struct {
	When     any
	Then     []any
	Says     string
	Event    reflect.Type
	Listener laravel.Listener
}

// On synchronizes actions in the request that caused the When action.
func On[E any](when any, says string, handle func(context.Context, E) error, then ...any) Sync {
	return Sync{When: when, Then: then, Says: says, Event: reflect.TypeFor[E](), Listener: laravel.Listen(handle)}
}

// OnQueued synchronizes actions in a queued job, for slow work such as
// fetching a web page.
func OnQueued[E, J any](when any, says string, job func(E) J, then ...any) Sync {
	return Sync{When: when, Then: then, Says: says, Event: reflect.TypeFor[E](), Listener: laravel.ListenQueued(job)}
}

// App is a composition of concepts, listed in dependence order so each
// concept is explained after the concepts it depends on, and the mechanisms
// that work for them. Synchronizations connect concepts only.
type App struct {
	Name       string
	Include    []Spec
	Mechanisms []Spec
	Syncs      []Sync
}

// Key is the concept's identifier in code: the name of its Go package,
// taken from its first Go action. A concept whose actions all run on the
// device is keyed by its name, lowercased without spaces.
func (s Spec) Key() string {
	for _, action := range s.Actions {
		if action.Func != nil {
			pkg, _ := funcName(action.Func)

			return pkg
		}
	}

	return strings.ToLower(strings.ReplaceAll(s.Name, " ", ""))
}

// Name is the action's name in Jackson's notation, such as "save".
func (a Action) Name() string {
	if a.Func == nil {
		return a.Device
	}

	_, name := funcName(a.Func)

	return name
}

// ActionName names any action function as "concept.action", such as
// "bookmark.save".
func ActionName(fn any) string {
	pkg, name := funcName(fn)

	return pkg + "." + name
}

// Listeners returns the event listeners for every synchronization.
func (a App) Listeners() []laravel.Listener {
	listeners := make([]laravel.Listener, 0, len(a.Syncs))
	for _, sync := range a.Syncs {
		listeners = append(listeners, sync.Listener)
	}

	return listeners
}

// SyncsFor returns the synchronizations that involve the concept.
func (a App) SyncsFor(spec Spec) []Sync {
	var syncs []Sync
	for _, sync := range a.Syncs {
		for _, fn := range append([]any{sync.When}, sync.Then...) {
			if pkg, _ := funcName(fn); pkg == spec.Key() {
				syncs = append(syncs, sync)

				break
			}
		}
	}

	return syncs
}

// FuncPath returns the import path and function name of a Go function,
// including a method expression such as (*Client).Generate, which is named
// by its method.
func FuncPath(fn any) (path, name string) {
	value := reflect.ValueOf(fn)
	if value.Kind() != reflect.Func {
		panic(fmt.Sprintf("concept: %T is not a function", fn))
	}

	full := runtime.FuncForPC(value.Pointer()).Name()
	slash := strings.LastIndex(full, "/")
	dot := slash + strings.Index(full[slash:], ".")

	return full[:dot], full[strings.LastIndex(full, ".")+1:]
}

func funcName(fn any) (pkg, name string) {
	path, name := FuncPath(fn)

	return path[strings.LastIndex(path, "/")+1:], lowerFirst(name)
}

func lowerFirst(s string) string {
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])

	return string(runes)
}
