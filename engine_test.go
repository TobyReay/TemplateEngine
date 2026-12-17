package TemplateEngine

import "testing"

// adjust this to match your real Settings type
var testSettings = Settings{
	startPrefix: "{{",
	endPrefix:   "}}",
}

func TestSetAndExecute(t *testing.T) {
	eng := New(testSettings)
	eng.Set("name", "Alice")
	eng.Set("role", "admin")

	got := eng.Execute("Hello {{name}}, you are {{role}}")
	want := "Hello Alice, you are admin"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetOverwrites(t *testing.T) {
	eng := New(testSettings)
	eng.Set("name", "Alice")
	eng.Set("name", "Bob")

	got := eng.Execute("{{name}}")
	if got != "Bob" {
		t.Errorf("got %q, want %q", got, "Bob")
	}
}

func TestDelete(t *testing.T) {
	eng := New(testSettings)
	eng.Set("name", "Alice")
	eng.Set("role", "admin")

	eng.Delete("role")

	got := eng.Execute("Hello {{name}} ({{role}})")
	// missing vars stay as-is with your current Execute
	want := "Hello Alice ({{role}})"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDeleteAll(t *testing.T) {
	eng := New(testSettings)
	eng.Set("name", "Alice")
	eng.Set("role", "admin")

	eng.DeleteAll()

	got := eng.Execute("{{name}} {{role}}")
	want := "{{name}} {{role}}"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExecuteNoVars(t *testing.T) {
	eng := New(testSettings)
	got := eng.Execute("plain text")
	if got != "plain text" {
		t.Errorf("got %q", got)
	}
}

func TestSetMany(t *testing.T) {
	eng := New(testSettings)
	eng.SetMany(map[string]any{
		"name": "Alice",
		"role": "admin",
	})

	got := eng.Execute("{{name}} is {{role}}")
	if got != "Alice is admin" {
		t.Errorf("got %q", got)
	}
}