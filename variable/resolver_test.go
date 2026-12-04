package variable_test

import (
	"reflect"
	"testing"

	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/variable"
)

func TestResolveBasic(t *testing.T) {
	env := &store.Environment{Variables: `{"baseUrl":"http://localhost","token":"abc"}`}
	r, err := variable.NewResolver(env)
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("{{baseUrl}}/users")
	if got != "http://localhost/users" || len(missing) != 0 {
		t.Fatalf("got=%q missing=%v", got, missing)
	}
}

func TestResolveWhitespaceAndNames(t *testing.T) {
	env := &store.Environment{Variables: `{"base.url":"a","my-token":"b","v_1":"c"}`}
	r, err := variable.NewResolver(env)
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("{{ base.url }} {{my-token}} {{v_1}}")
	if got != "a b c" || len(missing) != 0 {
		t.Fatalf("got=%q missing=%v", got, missing)
	}
}

func TestResolveUndefined(t *testing.T) {
	r, err := variable.NewResolver(&store.Environment{Variables: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("{{a}} {{b}} {{a}}")
	if got != "{{a}} {{b}} {{a}}" {
		t.Fatalf("got=%q", got)
	}
	want := []string{"a", "b"}
	if !reflect.DeepEqual(missing, want) {
		t.Fatalf("missing=%v want=%v", missing, want)
	}
}

func TestResolveNoEnvironment(t *testing.T) {
	r, err := variable.NewResolver(nil)
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("{{x}}")
	if got != "{{x}}" || !reflect.DeepEqual(missing, []string{"x"}) {
		t.Fatalf("got=%q missing=%v", got, missing)
	}
}

func TestResolveSinglePass(t *testing.T) {
	env := &store.Environment{Variables: `{"a":"{{b}}","b":"value"}`}
	r, err := variable.NewResolver(env)
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("{{a}}")
	if got != "{{b}}" || len(missing) != 0 {
		t.Fatalf("got=%q missing=%v", got, missing)
	}
}

func TestResolveEmptyValue(t *testing.T) {
	env := &store.Environment{Variables: `{"empty":""}`}
	r, err := variable.NewResolver(env)
	if err != nil {
		t.Fatal(err)
	}
	got, missing := r.Resolve("x{{empty}}y")
	if got != "xy" || len(missing) != 0 {
		t.Fatalf("got=%q missing=%v", got, missing)
	}
}

func TestResolveMalformedLiteral(t *testing.T) {
	r, _ := variable.NewResolver(nil)
	got, missing := r.Resolve("{{ bad name }} {{ok}}")
	if got != "{{ bad name }} {{ok}}" {
		t.Fatalf("got=%q", got)
	}
	if !reflect.DeepEqual(missing, []string{"ok"}) {
		t.Fatalf("missing=%v", missing)
	}
}
