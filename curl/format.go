package curl

import (
	"net/url"
	"sort"
	"strings"

	"github.com/mhbidhan/lazycurl/store"
)

// Format produces one copy-pasteable shell line for a request. It does not
// mutate req.
func Format(req store.Request) string {
	copyReq := req
	store.NormalizeRequest(&copyReq)

	method := strings.ToUpper(strings.TrimSpace(copyReq.Method))
	if method == "" {
		method = "GET"
	}

	requestURL, err := url.Parse(copyReq.URL)
	if err != nil {
		requestURL = &url.URL{Scheme: "http", Host: ""}
	}
	values, _ := url.ParseQuery(requestURL.RawQuery)
	if query, err := store.ParseKeyValueFields(copyReq.Query); err == nil {
		for _, row := range query {
			if row.Enabled && strings.TrimSpace(row.Key) != "" {
				values.Add(row.Key, row.Value)
			}
		}
	}
	requestURL.RawQuery = values.Encode()

	args := []string{"curl", "-X", shellQuote(method), shellQuote(requestURL.String())}

	headers := []store.KeyValueField{}
	if parsed, err := store.ParseKeyValueFields(copyReq.Headers); err == nil {
		headers = parsed
	}
	sort.Slice(headers, func(i, j int) bool {
		if headers[i].Key == headers[j].Key {
			return headers[i].Value < headers[j].Value
		}
		return headers[i].Key < headers[j].Key
	})

	hasContentType := false
	for _, row := range headers {
		if !row.Enabled || strings.TrimSpace(row.Key) == "" {
			continue
		}
		if strings.EqualFold(row.Key, "Content-Type") {
			hasContentType = true
		}
		args = append(args, "-H", shellQuote(row.Key+": "+row.Value))
	}

	bodyType := copyReq.BodyType
	if bodyType == "" {
		bodyType = "none"
	}
	switch bodyType {
	case "raw":
		if !hasContentType {
			args = append(args, "-H", shellQuote("Content-Type: "+rawContentType(copyReq.BodyRawType)))
		}
		args = append(args, "--data-raw", shellQuote(copyReq.Body))
	case "x-www-form-urlencoded":
		if !hasContentType {
			args = append(args, "-H", shellQuote("Content-Type: application/x-www-form-urlencoded"))
		}
		rows, _ := store.ParseKeyValueFields(copyReq.BodyURLEncoded)
		for _, row := range rows {
			if !row.Enabled || strings.TrimSpace(row.Key) == "" {
				continue
			}
			args = append(args, "--data-urlencode", shellQuote(row.Key+"="+row.Value))
		}
	case "form-data":
		rows, _ := store.ParseKeyValueFields(copyReq.BodyFormData)
		for _, row := range rows {
			if !row.Enabled || strings.TrimSpace(row.Key) == "" {
				continue
			}
			value := row.Value
			if row.Type == "file" {
				value = "@" + value
			}
			args = append(args, "-F", shellQuote(row.Key+"="+value))
		}
	case "binary":
		if !hasContentType {
			args = append(args, "-H", shellQuote("Content-Type: application/octet-stream"))
		}
		args = append(args, "--data-binary", shellQuote("@"+copyReq.Body))
	}

	return strings.Join(args, " ")
}

func rawContentType(rawType string) string {
	switch rawType {
	case "json":
		return "application/json"
	case "html":
		return "text/html; charset=utf-8"
	case "text":
		return "text/plain; charset=utf-8"
	}
	return "text/plain; charset=utf-8"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
