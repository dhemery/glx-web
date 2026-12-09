package context

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"text/template"
)

type templateEvaluator struct {
	Template  *template.Template
	Signature *templateSignature
}

type templateSignature struct {
	Parameters []string
	Required   int
	Variadic   bool
}

func (e *templateEvaluator) Name() string {
	return strings.Fields(e.Template.Name())[0]
}

func (e *templateEvaluator) Evaluate(args []any) (string, error) {
	if e.Signature == nil {
		s, err := parseSignature(e.Template.Name())
		if err != nil {
			return "", fmt.Errorf("%q (template %q): parsing signature: %w",
				e.Name(), e.Template.Name(), err)
		}
		e.Signature = s
	}

	dot, err := e.Signature.Bind(args)
	if err != nil {
		return "", fmt.Errorf("%q (template %q): binding args: %w",
			e.Name(), e.Template.Name(), err)
	}

	var b bytes.Buffer
	if err := e.Template.Execute(&b, dot); err != nil {
		return "", err
	}
	return b.String(), nil
}

var errAfterVariadic = errors.New("after variadic parameter")
var errAfterOptional = errors.New("after optional or variadic parameter")

type errTooManyArgs struct {
	accepted int
	given    int
}

func (e errTooManyArgs) Error() string {
	return fmt.Sprintf("too many arguments: accepts %d, got %d", e.accepted, e.given)
}

type errTooFewArgs struct {
	required int
	given    int
}

func (e errTooFewArgs) Error() string {
	return fmt.Sprintf("not enough arguments: requires %d, got %d", e.required, e.given)
}

func parseSignature(decl string) (*templateSignature, error) {
	var s = new(templateSignature)
	fields := strings.Fields(decl)

	if len(fields) == 1 {
		return s, nil
	}

	for _, field := range fields[1:] {
		switch {
		case strings.HasSuffix(field, "?"):
			if s.Variadic {
				return nil, fmt.Errorf("parameter %q: %w", field, errAfterVariadic)
			}
			parameter := strings.TrimSuffix(field, "?")
			s.Parameters = append(s.Parameters, parameter)
		case strings.HasSuffix(field, "..."):
			if s.Variadic {
				return nil, fmt.Errorf("parameter %q: %w", field, errAfterVariadic)
			}
			parameter := strings.TrimSuffix(field, "...")
			s.Parameters = append(s.Parameters, parameter)
			s.Variadic = true
		default:
			if len(s.Parameters) > s.Required {
				return nil, fmt.Errorf("parameter %q: %w", field, errAfterOptional)
			}
			s.Parameters = append(s.Parameters, field)
			s.Required++
		}
	}
	return s, nil
}

func (s *templateSignature) Bind(args []any) (any, error) {
	nParams := len(s.Parameters)
	nArgs := len(args)

	// 0 parameters is a special case.
	if nParams == 0 {
		switch nArgs {
		case 0:
			return nil, nil
		case 1:
			return args[0], nil
		default:
			return nil, errTooManyArgs{accepted: 1, given: nArgs}
		}
	}

	if nArgs < s.Required {
		return nil, errTooFewArgs{required: s.Required, given: len(args)}
	}

	var dot = make(map[string]any)
	var nCopy = nArgs   // Number of params to bind to args one-to-one.
	var nFill = nParams // Number of params to bind to args or nil.

	switch s.Variadic {
	case false:
		if nArgs > nParams {
			return nil, errTooManyArgs{accepted: nParams, given: nArgs}
		}
	case true:
		// If there are enough args to supply the variadic param, bind
		// the param here and remember to skip it during the copy and
		// fill loops. If there aren't enough args, the fill loop will
		// bind it to nil.
		if nArgs >= nFill {
			// Remember to copy and fill only up to the last
			// non-variadic param.
			nCopy = nParams - 1
			nFill = nCopy
			// Bind the variadic param.
			dot[s.Parameters[nFill]] = args[nFill:]
		}
	}

	for i := range nCopy {
		dot[s.Parameters[i]] = args[i]
	}

	// Bind any unbound parameters to nil.
	for i := len(dot); i < nFill; i++ {
		dot[s.Parameters[i]] = nil
	}

	return dot, nil
}
