package curl

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/mhbidhan/lazycurl/store"
)

func TestFormatDeterministicQuotingAndContentType(t *testing.T) {
	req := store.Request{
		Method:      "post",
		URL:         "https://example.com/api?old=1",
		BodyType:    "raw",
		BodyRawType: "json",
		Body:        `{"x":"'"}`,
		Query:       store.MarshalKeyValueFields([]store.KeyValueField{{Key: "q", Value: "1", Enabled: true}, {Key: "disabled", Value: "x", Enabled: false}}),
		Headers: store.MarshalKeyValueFields([]store.KeyValueField{
			{Key: "X-B", Value: "2", Enabled: true},
			{Key: "X-A", Value: "1", Enabled: true},
			{Key: "X-Off", Value: "no", Enabled: false},
			{Key: "", Value: "no", Enabled: true},
		}),
	}
	got := Format(req)
	if !strings.HasPrefix(got, `curl -X 'POST' 'https://example.com/api?old=1&q=1' `) {
		t.Fatalf("prefix=%s", got)
	}
	if strings.Contains(got, "X-Off") || strings.Contains(got, "disabled") {
		t.Fatalf("disabled row rendered: %s", got)
	}
	if !strings.Contains(got, `Content-Type: application/json`) {
		t.Fatalf("content type missing: %s", got)
	}
	if !strings.Contains(got, `'\''`) {
		t.Fatalf("single quote not escaped: %s", got)
	}
	if strings.Index(got, "X-A") > strings.Index(got, "X-B") {
		t.Fatalf("headers not sorted: %s", got)
	}
}

func TestFormatBodyTypes(t *testing.T) {
	base := store.Request{Method: "POST", URL: "https://example.com"}
	raw := base
	raw.BodyType = "raw"
	raw.Body = "hello"
	if !strings.Contains(Format(raw), "--data-raw 'hello'") {
		t.Fatal(Format(raw))
	}

	urlencoded := base
	urlencoded.BodyType = "x-www-form-urlencoded"
	urlencoded.BodyURLEncoded = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "b", Enabled: true}})
	out := Format(urlencoded)
	if !strings.Contains(out, "--data-urlencode 'a=b'") || !strings.Contains(out, "application/x-www-form-urlencoded") {
		t.Fatal(out)
	}

	form := base
	form.BodyType = "form-data"
	form.BodyFormData = store.MarshalKeyValueFields([]store.KeyValueField{{Key: "a", Value: "b", Enabled: true}, {Key: "f", Value: "/tmp/x", Type: "file", Enabled: true}})
	out = Format(form)
	if !strings.Contains(out, "-F 'a=b'") || !strings.Contains(out, "-F 'f=@/tmp/x'") {
		t.Fatal(out)
	}

	binary := base
	binary.BodyType = "binary"
	binary.Body = "/tmp/x"
	out = Format(binary)
	if !strings.Contains(out, "--data-binary '@/tmp/x'") || !strings.Contains(out, "application/octet-stream") {
		t.Fatal(out)
	}

	none := base
	none.BodyType = "none"
	if strings.Contains(Format(none), "--data") {
		t.Fatal(Format(none))
	}
}

func TestRoundTripParseFormat(t *testing.T) {
	req := store.Request{
		Method:         "PUT",
		URL:            "https://example.com/path",
		BodyType:       "raw",
		BodyRawType:    "json",
		Body:           `{"ok":true}`,
		Query:          store.MarshalKeyValueFields([]store.KeyValueField{{Key: "q", Value: "1", Enabled: true}}),
		Headers:        store.MarshalKeyValueFields([]store.KeyValueField{{Key: "X-Test", Value: "yes", Enabled: true}, {Key: "X-Tag", Value: "one", Enabled: true}, {Key: "X-Tag", Value: "two", Enabled: true}, {Key: "Content-Type", Value: "application/json", Enabled: true}}),
		BodyFormData:   "[]",
		BodyURLEncoded: "[]",
	}
	store.NormalizeRequest(&req)
	// Format emits deterministic sorted headers; Parse preserves emitted order.
	sortHeaders(&req)
	formatted := Format(req)
	got, err := Parse(formatted)
	if err != nil {
		t.Fatalf("%v: %s", err, formatted)
	}
	store.NormalizeRequest(&got)
	if !reflect.DeepEqual(got, req) {
		t.Fatalf("round trip mismatch\ngot=%+v\nwant=%+v\ncurl=%s", got, req, formatted)
	}
}

func sortHeaders(req *store.Request) {
	rows, _ := store.ParseKeyValueFields(req.Headers)
	sort.Slice(rows, func(i, j int) bool { return rows[i].Key < rows[j].Key })
	req.Headers = store.MarshalKeyValueFields(rows)
}
