package context

import (
	"fmt"
	"text/template"
)

// Context holds information about the current state of rendering.
// Templates can access the Context via the context function.
type Context interface {
	// Data returns the user-supplied custom data  read from the config
	// file.
	Data() any

	// Globals returns a map that templates can use to share information
	// globally. Globals is initially empty. Its state persists from one
	// template to the next.
	Globals() map[string]any

	// Locals returns a map that templates can use to share information
	// while rendering a single file. Each Site, Type, and Entity template
	// starts with a new, empty Locals.
	Locals() map[string]any

	// Path returns the path to the file being rendered, relative to the
	// output directory.
	Path() string
}

var _ Context = &ctx{}

// New creates a new execution context with the given data.
// The result implements [Context].
func New(data any) (*ctx, template.FuncMap) {
	c := &ctx{
		data:               data,
		globals:            make(map[string]any),
		templateEvaluators: make(map[string]*templateEvaluator),
	}
	return c, newFuncMap(c)
}

type ctx struct {
	data               any
	globals            map[string]any
	locals             map[string]any
	path               string
	templateEvaluators map[string]*templateEvaluator
}

func (c *ctx) Data() any {
	return c.data
}

func (c *ctx) Globals() map[string]any {
	return c.globals
}

func (c *ctx) Locals() map[string]any {
	return c.locals
}

func (c *ctx) Path() string {
	return c.path
}

func (c *ctx) StartPage(path string, tmpl *template.Template) {
	c.locals = make(map[string]any)
	c.path = path
	for _, t := range tmpl.Templates() {
		e := &templateEvaluator{Template: t}
		c.templateEvaluators[e.Name()] = e
	}
}

func (c *ctx) eval(name string, args ...any) (string, error) {
	e, ok := c.templateEvaluators[name]
	if !ok {
		return "", fmt.Errorf("%q: no such template", name)
	}
	return e.Evaluate(args)
}
