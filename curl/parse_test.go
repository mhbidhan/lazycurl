package curl

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/mhbidhan/lazycurl/store"
)

func rows(t *testing.T, raw string) []store.KeyValueField {
	t.Helper()
	rows, err := store.ParseKeyValueFields(raw)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestParseBrowserCopyAsCurl(t *testing.T) {
	command := `curl 'https://example.com/api?q=1&tag=a&tag=b' \
  -H 'Accept: application/json' \
  -H 'X-Tag: one' \
  -H 'X-Tag: two' \
  -H 'Authorization: Bearer token' \
  --data-raw '{"ok":true}' \
  --compressed -L -k -s -v -i --http1.1 --http2`

	req, err := Parse(command)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" || req.URL != "https://example.com/api" {
		t.Fatalf("method/url=%s %s", req.Method, req.URL)
	}
	if req.BodyType != "raw" || req.BodyRawType != "json" || req.Body != `{"ok":true}` {
		t.Fatalf("body=%+v", req)
	}
	if got := rows(t, req.Query); len(got) != 3 || got[0].Key != "q" || got[1].Value != "a" || got[2].Value != "b" {
		t.Fatalf("query=%+v", got)
	}
	if got := rows(t, req.Headers); len(got) != 4 {
		t.Fatalf("headers=%+v", got)
	}
}

func TestParseExplicitMethodWinsAndBasicAuthCookies(t *testing.T) {
	req, err := Parse(`curl -X GET -d 'x=1' -u user:pass -b 'sid=1; other=2' https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "GET" {
		t.Fatalf("method=%s", req.Method)
	}
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	foundAuth, foundCookie := false, false
	for _, row := range rows(t, req.Headers) {
		if row.Key == "Authorization" && row.Value == wantAuth {
			foundAuth = true
		}
		if row.Key == "Cookie" && row.Value == "sid=1; other=2" {
			foundCookie = true
		}
	}
	if !foundAuth || !foundCookie {
		t.Fatalf("headers=%+v", rows(t, req.Headers))
	}
}

func TestParseRawMultipleDataJoinedWithAmpersand(t *testing.T) {
	req, err := Parse(`curl -d a=1 -d b=2 https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Body != "a=1&b=2" || req.BodyType != "raw" {
		t.Fatalf("body=%q type=%q", req.Body, req.BodyType)
	}
}

func TestParseURLEncodedFormBinaryAndFormData(t *testing.T) {
	req, err := Parse(`curl --data-urlencode 'a b=c+d' https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	if req.BodyType != "x-www-form-urlencoded" || req.Method != "POST" {
		t.Fatalf("type=%s method=%s", req.BodyType, req.Method)
	}
	if got := rows(t, req.BodyURLEncoded); len(got) != 1 || got[0].Key != "a b" || got[0].Value != "c+d" {
		t.Fatalf("urlencoded=%+v", got)
	}

	req, err = Parse(`curl -F key=value -F file=@/tmp/x https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	if req.BodyType != "form-data" {
		t.Fatalf("type=%s", req.BodyType)
	}
	got := rows(t, req.BodyFormData)
	if len(got) != 2 || got[0].Key != "key" || got[1].Type != "file" || got[1].Value != "/tmp/x" {
		t.Fatalf("form=%+v", got)
	}

	req, err = Parse(`curl --data-binary @/tmp/x https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	if req.BodyType != "binary" || req.Body != "/tmp/x" {
		t.Fatalf("binary=%+v", req)
	}
}

func TestParseShellQuotingContinuationsAndANSIC(t *testing.T) {
	command := "curl https://example.com -H 'X-Test: ok' -d \"$'a\\n'\" --data-raw 'it''s' \\\n --compressed"
	_ = command
	req, err := Parse("curl https://example.com -H \"X-Test: ok\" --data-raw $'a\\nb' \\\n --compressed")
	if err != nil {
		t.Fatal(err)
	}
	if req.Body != "a\nb" {
		t.Fatalf("body=%q", req.Body)
	}
	for _, row := range rows(t, req.Headers) {
		if row.Key == "X-Test" && row.Value != "ok" {
			t.Fatalf("header=%+v", row)
		}
	}
}

func TestParseRejectsUnmatchedQuotesUnknownFlagsAndUnsupportedData(t *testing.T) {
	for _, command := range []string{
		`curl 'https://example.com`,
		`curl "https://example.com`,
		`curl https://example.com --definitely-unknown`,
		`curl https://example.com -d @file`,
		`curl https://example.com --data-urlencode @file`,
		`curl https://example.com -F key=@`,
	} {
		if _, err := Parse(command); err == nil {
			t.Fatalf("accepted %q", command)
		}
	}
}

func TestParseFormStringDoesNotCreateFile(t *testing.T) {
	req, err := Parse(`curl -F key=@path --form-string other=@path https://example.com`)
	if err != nil {
		t.Fatal(err)
	}
	got := rows(t, req.BodyFormData)
	// -F key=@path creates a file; --form-string other=@path remains text.
	if len(got) != 2 || got[0].Type != "file" || got[1].Type != "text" || got[1].Value != "@path" {
		t.Fatalf("form=%+v", got)
	}
	if strings.Contains(req.BodyFormData, "multipart") {
		t.Fatalf("unexpected body %q", req.BodyFormData)
	}
}
