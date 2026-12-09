package commands_test

import (
	"os"
	"testing"

	"app/commands"
)

func TestGeneratedTypesAreCurrent(t *testing.T) {
	want, err := commands.TypeScript()
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile("../" + commands.GeneratedTypes)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(want) {
		t.Fatalf("%s is out of date: run `laravel types`", commands.GeneratedTypes)
	}
}
