// Package variable resolves single-pass {{name}} placeholders in request text.
package variable

import (
	"strings"
	"unicode"

	"github.com/mhbidhan/lazycurl/store"
)

// Resolver resolves names against a collection environment.
type Resolver struct {
	Values map[string]string
}

// NewResolver builds a resolver from an environment. A nil environment has no
// variables. Invalid stored variable JSON is returned.
func NewResolver(env *store.Environment) (*Resolver, error) {
	values := make(map[string]string)
	if env != nil {
		vars, err := store.ParseVariables(env.Variables)
		if err != nil {
			return nil, err
		}
		for _, variable := range vars {
			values[variable.Key] = variable.Value
		}
	}
	return &Resolver{Values: values}, nil
}

// Resolve substitutes every known {{name}} in a single pass and returns a
// deduplicated list of undefined names in first-seen order. Unknown or malformed
// placeholders are left literal. Values containing placeholders are not
// recursively resolved.
func (r *Resolver) Resolve(text string) (string, []string) {
	if r == nil {
		r = &Resolver{}
	}

	var out strings.Builder
	var missing []string
	seenMissing := make(map[string]struct{})

	for i := 0; i < len(text); {
		start := strings.Index(text[i:], "{{")
		if start < 0 {
			out.WriteString(text[i:])
			break
		}
		start += i
		endRel := strings.Index(text[start+2:], "}}")
		if endRel < 0 {
			out.WriteString(text[i:])
			break
		}
		end := start + 2 + endRel
		name := strings.TrimSpace(text[start+2 : end])
		if !validName(name) {
			out.WriteString(text[i : end+2])
			i = end + 2
			continue
		}

		out.WriteString(text[i:start])
		value, ok := r.Values[name]
		if !ok {
			if _, seen := seenMissing[name]; !seen {
				missing = append(missing, name)
				seenMissing[name] = struct{}{}
			}
			// Keep malformed/undefined output unchanged until the caller decides
			// whether to block execution.
			out.WriteString(text[start : end+2])
		} else {
			out.WriteString(value)
		}
		i = end + 2
	}
	return out.String(), missing
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' && r != '.' {
			return false
		}
	}
	return true
}
