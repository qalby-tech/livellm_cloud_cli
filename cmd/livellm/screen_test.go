package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// screen-server ID reads the state and says it in words; a state that
// needs something names the command for it.
func TestScreenServerShow(t *testing.T) {
	for _, c := range []struct {
		answer, summary, next string
	}{
		{`{"state":"working","detail":"virtual monitor on the GPU"}`, "The screen server works: virtual monitor on the GPU", ""},
		{`{"state":"installing"}`, "Installing the screen server.", ""},
		{`{"state":"failed","detail":"download refused","log":["a","b"]}`, "The screen server didn't install: download refused", "livellm screen-server install box tries again"},
		{`{"state":"none"}`, "No screen server on this machine.", "livellm screen-server install box"},
		{`{"state":"unsupported"}`, "Not a Windows machine: its screen needs no server.", ""},
		{`{"state":"later"}`, "The screen server's state isn't known right now.", ""},
	} {
		f := &fakeAlerts{status: 200, answer: c.answer}
		f.serve(t)
		out, err := stdoutOf(t, func() error { return cmdScreenServer([]string{"box"}) })
		if err != nil {
			t.Fatal(err)
		}
		if f.method != "GET" || f.path != "/v1/workloads/box/screen-server" {
			t.Fatalf("sent %s %s", f.method, f.path)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		if got["summary"] != c.summary {
			t.Errorf("%s: summary %q, want %q", c.answer, got["summary"], c.summary)
		}
		if n, _ := got["next"].(string); n != c.next {
			t.Errorf("%s: next %q, want %q", c.answer, n, c.next)
		}
	}
}

// screen-server install ID posts with no body and says how to follow it;
// its client waits well past the API's hold (about 45 s).
func TestScreenServerInstall(t *testing.T) {
	if screenClient.Timeout < 2*time.Minute {
		t.Fatalf("screen server client waits %s; the API holds an install about 45 s", screenClient.Timeout)
	}
	f := &fakeAlerts{status: 202, answer: `{"state":"installing","detail":"started"}`}
	f.serve(t)
	out, err := stdoutOf(t, func() error { return cmdScreenServer([]string{"install", "box"}) })
	if err != nil {
		t.Fatal(err)
	}
	if f.method != "POST" || f.path != "/v1/workloads/box/screen-server" || f.body != nil {
		t.Fatalf("sent %s %s %v", f.method, f.path, f.body)
	}
	if !strings.Contains(out, `"livellm screen-server box shows how it goes`) || !strings.Contains(out, "Installing the screen server: started") {
		t.Fatalf("printed %s", out)
	}
}

// The router's 404 (an API without the route) is said as such; the API's
// own refusals keep its words.
func TestScreenServerRefusals(t *testing.T) {
	f := &fakeAlerts{status: 404, answer: "404 page not found\n"}
	f.serve(t)
	err := cmdScreenServer([]string{"box"})
	var p *problem
	if !asProblem(err, &p) || !strings.Contains(p.Msg, "isn't available on this server") || !strings.Contains(p.Next, "0.103.7") {
		t.Fatalf("router 404: %v", err)
	}
	for _, c := range []struct {
		status int
		answer string
	}{
		{404, `{"error":"No such resource, or it isn't a machine."}`},
		{409, `{"error":"box is stopped: start it first.","code":"machine_stopped"}`},
		{422, `{"error":"box isn't a Windows machine.","code":"screen_server_unsupported"}`},
		{504, `{"error":"box doesn't answer the platform.","code":"machine_unreachable"}`},
	} {
		f = &fakeAlerts{status: c.status, answer: c.answer}
		f.serve(t)
		err = cmdScreenServer([]string{"install", "box"})
		var want map[string]any
		_ = json.Unmarshal([]byte(c.answer), &want)
		if !asProblem(err, &p) || p.Status != c.status || p.Msg != want["error"] {
			t.Fatalf("%d: %v", c.status, err)
		}
	}
	if err := cmdScreenServer([]string{"box", "extra"}); err == nil || !strings.Contains(err.Error(), "takes nothing more") {
		t.Fatalf("extra args: %v", err)
	}
}

// node-ports prints the range and the numbers in use as the API answers.
func TestNodePorts(t *testing.T) {
	f := &fakeAlerts{status: 200, answer: `{"from":30000,"to":32767,"inUse":[{"port":30022,"resource":"box"},{"port":31984,"resource":"box","group":"stream"}]}`}
	f.serve(t)
	out, err := stdoutOf(t, func() error { return cmdNodePorts(nil) })
	if err != nil {
		t.Fatal(err)
	}
	if f.method != "GET" || f.path != "/v1/node-ports" {
		t.Fatalf("sent %s %s", f.method, f.path)
	}
	var got struct {
		From, To int
		InUse    []struct {
			Port            int
			Resource, Group string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got.From != 30000 || got.To != 32767 || len(got.InUse) != 2 || got.InUse[1].Group != "stream" || got.InUse[1].Port != 31984 {
		t.Fatalf("printed %s", out)
	}

	f = &fakeAlerts{status: 404, answer: "404 page not found\n"}
	f.serve(t)
	err = cmdNodePorts(nil)
	var p *problem
	if !asProblem(err, &p) || !strings.Contains(p.Next, "0.103.7") {
		t.Fatalf("router 404: %v", err)
	}
	if err := cmdNodePorts([]string{"x"}); err == nil {
		t.Fatal("extra args taken")
	}
}
