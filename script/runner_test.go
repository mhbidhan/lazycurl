package script

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestNodeRunnerMissingNode(t *testing.T) {
	r := &NodeRunner{NodePath: "definitely-not-a-node-binary"}
	_, err := r.Run(context.Background(), "console.log('hi')", Input{Phase: PhasePre, Env: map[string]string{}, Request: Request{Method: "GET", URL: "https://example.com"}})
	if err == nil || !strings.Contains(err.Error(), "node executable not found") {
		t.Fatalf("err=%v", err)
	}
}

func TestNodeRunnerPreScript(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	r := NewNodeRunner()
	res, err := r.Run(context.Background(), `
		lz.env.set('token', 'abc');
		lz.req.method = 'POST';
		lz.req.url = lz.req.url + '/users';
		lz.req.headers.push({key:'X-Test', value:lz.env.get('token'), enabled:true, type:'text'});
		console.log('hello', 1);
	`, Input{Phase: PhasePre, Env: map[string]string{"base": "x"}, Request: Request{Method: "GET", URL: "https://api.example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Env["token"] != "abc" {
		t.Fatalf("env=%v", res.Env)
	}
	if res.Request == nil || res.Request.Method != "POST" || res.Request.URL != "https://api.example.com/users" {
		t.Fatalf("req=%+v", res.Request)
	}
	if len(res.Logs) != 1 || !strings.Contains(res.Logs[0], "hello 1") {
		t.Fatalf("logs=%v", res.Logs)
	}
}

func TestNodeRunnerPostScriptAndNoEnv(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	r := NewNodeRunner()
	res, err := r.Run(context.Background(), `
		lz.res.statusCode = 201;
		lz.res.body = 'changed';
	`, Input{Phase: PhasePost, Env: map[string]string{}, Request: Request{Method: "GET", URL: "https://x"}, Response: &Response{StatusCode: 200, Status: "200 OK", Body: "old", Headers: map[string][]string{}, Cookies: []Cookie{}}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Response == nil || res.Response.StatusCode != 201 || res.Response.Body != "changed" {
		t.Fatalf("resp=%+v", res.Response)
	}

	_, err = r.Run(context.Background(), `lz.env.set('a','b')`, Input{Phase: PhasePre, Env: nil, Request: Request{Method: "GET", URL: "https://x"}})
	if err == nil || !strings.Contains(err.Error(), "no active environment") {
		t.Fatalf("err=%v", err)
	}
}
