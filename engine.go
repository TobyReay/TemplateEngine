package TemplateEngine

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Engine struct {
	vars     map[string]any
	settings Settings
}

func New(settings Settings) *Engine {
	return &Engine{
		vars:     make(map[string]any), 
		settings: settings,
	}
}

func (e *Engine) Set(name string, value any) {
	e.vars[name] = value
}

func (e *Engine) SetMany(vals map[string]any) {
	for key, val := range vals {
		e.Set(key, val)
	}
}

func (e *Engine) Delete(name string) {
	delete(e.vars, name)
}

func (e *Engine) DeleteAll() {
	e.vars = make(map[string]any)
}

func (e *Engine) Execute(s string) string {
	output := s
	for key, val := range e.vars {
		placeholder := fmt.Sprintf("%s%s%s", e.settings.startPrefix, key, e.settings.endPrefix)
		output = strings.ReplaceAll(output, placeholder, stringValue(val))
	}
	return output
}

func (e *Engine) ExecuteFile(path string) (string, error) {
	contents, err := readFile(path)
	if err != nil {
		return "", err
	}
	return e.Execute(contents), nil
}

func readFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	
	data, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func stringValue(v any) string {
	if s, ok := v.(fmt.Stringer); ok {
		return s.String()
	}
	return fmt.Sprint(v)
}