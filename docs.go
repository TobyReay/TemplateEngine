// Package TemplateEngine provides a simple variable-substitution engine.
//
// It replaces named placeholders in strings (or files) with values you
// previously stored. Placeholders are formed from a configurable prefix
// and suffix (for example "{{name}}" when startPrefix is "{{" and
// endPrefix is "}}").
//
// Values may be of any type. Types that implement fmt.Stringer use their
// String method; everything else is formatted with fmt.Sprint.
//
// Basic usage:
//
//	eng := TemplateEngine.New(TemplateEngine.Settings{
//		StartPrefix: "{{",
//		EndPrefix:   "}}",
//	})
//
//	eng.Set("name", "Alice")
//	eng.Set("role", "admin")
//
//	out := eng.Execute("Hello {{name}}, you are {{role}}")
//	// out == "Hello Alice, you are admin"
//
//	// Load and render a file
//	out, err := eng.ExecuteFile("template.txt")
//
// Missing variables are left unchanged in the output.
package TemplateEngine