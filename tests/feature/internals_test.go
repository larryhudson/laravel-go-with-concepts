package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestOnlyDevelopersCanOpenTheDeveloperGuide(t *testing.T) {
	client := tests.New(t)
	reader, developer := client.Create(factories.User), client.Create(factories.User)
	developer.Developer = true

	client.Get("/guide/internals").AssertRedirect("/login")
	client.ActingAs(&reader).Get("/guide/internals").AssertNotFound()
	client.ActingAs(&reader).Get("/guide").AssertOK().AssertProp("user.developer", false)

	client.ActingAs(&developer).Get("/guide/internals").AssertOK().AssertInertia("Internals").
		AssertProp("mechanisms.0.name", "Speech").
		AssertProp("mechanisms.0.usedBy.0", "Narration").
		AssertProp("concepts.3.uses.0", "Speech")
}
