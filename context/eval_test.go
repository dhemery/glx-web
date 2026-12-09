package context

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type parseSignatureTest struct {
	templateName  string
	wantSignature *templateSignature
	wantErr       error
}

var parseSignatureTests = []parseSignatureTest{
	{
		templateName: "func",
		wantSignature: &templateSignature{
			Parameters: nil,
			Required:   0,
			Variadic:   false,
		},
	},
	{
		templateName: "func req",
		wantSignature: &templateSignature{
			Parameters: []string{"req"},
			Required:   1,
			Variadic:   false,
		},
	},
	{
		templateName: "func req1 req2 req3",
		wantSignature: &templateSignature{
			Parameters: []string{"req1", "req2", "req3"},
			Required:   3,
			Variadic:   false,
		},
	},
	{
		templateName: "func opt?",
		wantSignature: &templateSignature{
			Parameters: []string{"opt"},
			Required:   0,
			Variadic:   false,
		},
	},
	{
		templateName: "func opt1? opt2? opt3?",
		wantSignature: &templateSignature{
			Parameters: []string{"opt1", "opt2", "opt3"},
			Required:   0,
			Variadic:   false,
		},
	},
	{
		templateName: "func req1 req2 opt1? opt2?",
		wantSignature: &templateSignature{
			Parameters: []string{"req1", "req2", "opt1", "opt2"},
			Required:   2,
			Variadic:   false,
		},
	},
	{
		templateName: "func var...",
		wantSignature: &templateSignature{
			Parameters: []string{"var"},
			Required:   0,
			Variadic:   true,
		},
	},
	{
		templateName: "func req1 req2 opt1? opt2? var...",
		wantSignature: &templateSignature{
			Parameters: []string{"req1", "req2", "opt1", "opt2", "var"},
			Required:   2,
			Variadic:   true,
		},
	},
	{
		templateName: "func opt? req",
		wantErr:      errAfterOptional,
	},
	{
		templateName: "func var... req",
		wantErr:      errAfterOptional,
	},
	{
		templateName: "func var... opt?",
		wantErr:      errAfterVariadic,
	},
	{
		templateName: "func var1... var2...",
		wantErr:      errAfterVariadic,
	},
}

func TestParseSignature(t *testing.T) {
	for _, tc := range parseSignatureTests {
		t.Run(tc.templateName, func(t *testing.T) {
			got, err := parseSignature(tc.templateName)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("want error %v, got %v", tc.wantErr, err)
			}
			if diff := cmp.Diff(tc.wantSignature, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

type bindArgsTest struct {
	templateName string
	args         []any
	wantDot      any
	wantErr      error
}

var bindArgsTests = map[string]bindArgsTest{
	// Special case: If no parms and no args, dot is nil.
	"0 parms, 0 args": {
		templateName: "func",
		args:         nil,
		wantDot:      nil,
	},

	// Special case: If no parms and one arg, dot is single arg.
	"0 parms, 1 arg": {
		templateName: "func",
		args:         []any{"arg"},
		wantDot:      "arg",
	},
	"0 parms, 2 args": {
		templateName: "func",
		args:         []any{"arg1", "arg2"},
		wantErr:      errTooManyArgs{1, 2},
	},
	"1 required, 0 args": {
		templateName: "func req",
		args:         []any{},
		wantErr:      errTooFewArgs{1, 0},
	},
	"4 required, 3 args": {
		templateName: "func req1 req2 req3 req4",
		args:         []any{"arg1", "arg2", "arg3"},
		wantErr:      errTooFewArgs{4, 3},
	},
	"1 required, 1 arg": {
		templateName: "func req",
		args:         []any{"arg"},
		wantDot:      map[string]any{"req": "arg"},
	},
	"3 required, 3 args": {
		templateName: "func req1 req2 req3",
		args:         []any{"arg1", "arg2", "arg3"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"req3": "arg3",
		},
	},
	"1 required, 1 optional, 2 args": {
		templateName: "func req opt?",
		args:         []any{"arg1", "arg2"},
		wantDot: map[string]any{
			"req": "arg1",
			"opt": "arg2",
		},
	},
	"1 required, 3 optional, 4 args": {
		templateName: "func req opt1? opt2? opt3?",
		args:         []any{"arg1", "arg2", "arg3", "arg4"},
		wantDot: map[string]any{
			"req":  "arg1",
			"opt1": "arg2",
			"opt2": "arg3",
			"opt3": "arg4",
		},
	},
	"1 required, 1 optional, 1 arg": {
		templateName: "func req opt?",
		args:         []any{"arg1"},
		wantDot: map[string]any{
			"req": "arg1",
			"opt": nil,
		},
	},
	"1 required, 3 optional, 2 args": {
		templateName: "func req opt1? opt2? opt3?",
		args:         []any{"arg1", "arg2"},
		wantDot: map[string]any{
			"req":  "arg1",
			"opt1": "arg2",
			"opt2": nil,
			"opt3": nil,
		},
	},
	"1 required, variadic, 1 arg": {
		templateName: "func req var...",
		args:         []any{"arg"},
		wantDot: map[string]any{
			"req": "arg",
			"var": nil,
		},
	},
	"1 required, 2 args": {
		templateName: "func req",
		args:         []any{"arg1", "arg2"},
		wantErr:      errTooManyArgs{1, 2},
	},
	"1 required, variadic, 2 args": {
		templateName: "func req var...",
		args:         []any{"arg1", "arg2"},
		wantDot: map[string]any{
			"req": "arg1",
			"var": []any{"arg2"},
		},
	},
	"2 required, 2 optional, variadic, 2 args": {
		templateName: "func req1 req2 opt1? opt2? var...",
		args:         []any{"arg1", "arg2"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"opt1": nil,
			"opt2": nil,
			"var":  nil,
		},
	},
	"2 required, 2 optional, variadic, 3 args": {
		templateName: "func req1 req2 opt1? opt2? var...",
		args:         []any{"arg1", "arg2", "arg3"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"opt1": "arg3",
			"opt2": nil,
			"var":  nil,
		},
	},
	"2 required, 2 optional, variadic, 4 args": {
		templateName: "func req1 req2 opt1? opt2? var...",
		args:         []any{"arg1", "arg2", "arg3", "arg4"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"opt1": "arg3",
			"opt2": "arg4",
			"var":  nil,
		},
	},
	"2 required, 2 optional, variadic, 5 args": {
		templateName: "func req1 req2 opt1? opt2? var...",
		args:         []any{"arg1", "arg2", "arg3", "arg4", "arg5"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"opt1": "arg3",
			"opt2": "arg4",
			"var":  []any{"arg5"},
		},
	},
	"2 required, 2 optional, variadic, 6 args": {
		templateName: "func req1 req2 opt1? opt2? var...",
		args:         []any{"arg1", "arg2", "arg3", "arg4", "arg5", "arg6"},
		wantDot: map[string]any{
			"req1": "arg1",
			"req2": "arg2",
			"opt1": "arg3",
			"opt2": "arg4",
			"var":  []any{"arg5", "arg6"},
		},
	},
}

func TestBindArgs(t *testing.T) {
	for tn, tc := range bindArgsTests {
		t.Run(tn, func(t *testing.T) {
			s, err := parseSignature(tc.templateName)
			if err != nil {
				t.Fatal("INVALID TEST: parsing signature:", err)
			}

			dot, err := s.Bind(tc.args)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("want error %v, got %v", tc.wantErr, err)
			}
			if diff := cmp.Diff(tc.wantDot, dot); diff != "" {
				t.Error(diff)
			}
		})
	}
}
