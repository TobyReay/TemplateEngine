


# TemplateEngine

A tiny Go library for replacing named placeholders in strings or files.

## Install

```bash
go get github.com/TobyReay/TemplateEngine
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/TobyReay/TemplateEngine"
)

func main() {
    eng := TemplateEngine.New(TemplateEngine.Settings{
        StartPrefix: "{{",
        EndPrefix:   "}}",
    })

    eng.Set("name", "Alice")
    eng.Set("role", "admin")

    out := eng.Execute("Hello {{name}}, you are {{role}}")
    fmt.Println(out)
    // Hello Alice, you are admin

    // Or load from a file
    out, err := eng.ExecuteFile("template.txt")
    if err != nil {
        panic(err)
    }
    fmt.Println(out)
}
```

## API

- `New(settings Settings) *Engine` — create an engine
- `Set(name string, value any)` — store a variable
- `SetMany(vals map[string]any)` — store multiple variables
- `Delete(name string)` — remove a variable
- `DeleteAll()` — remove all variables
- `Execute(s string) string` — replace placeholders in a string
- `ExecuteFile(path string) (string, error)` — load a file and replace placeholders

Values of any type are accepted. Types that implement `fmt.Stringer` use their `String()` method; everything else is formatted with `fmt.Sprint`. Missing variables are left unchanged in the output.
