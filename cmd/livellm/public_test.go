package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const publicWorkspace = `{"name":"ws","spec":{"workloads":[
	{"id":"box","type":"vm-ubuntu","vm":{"public":true,"publicAddress":"203.0.113.34","allowCIDRs":["0.0.0.0/0"]}},
	{"id":"shut","type":"vm-ubuntu","vm":{"public":false}},
	{"id":"old","type":"vm-ubuntu","vm":{}},
	{"id":"web","type":"pod","pod":{"image":"nginx"}}]}}`

// create sends a machine's --public only when it is given (true or false),
// agreeing with the file's "public".
func TestCreateMachinePublic(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		_ = os.WriteFile(p, []byte(body), 0o600)
		return p
	}
	box := write("box.json", `{"id":"box"}`)
	on := write("on.json", `{"id":"box","public":true}`)
	web := write("web.json", `{"id":"web","image":"nginx"}`)

	for _, c := range []struct {
		name string
		args []string
		want map[string]any
	}{
		{"left out", []string{"vm-ubuntu", "-f", box}, map[string]any{"id": "box"}},
		{"on", []string{"vm-ubuntu", "-f", box, "--public=true"}, map[string]any{"id": "box", "public": true}},
		{"on, bare", []string{"vm-windows", "-f", box, "--public"}, map[string]any{"id": "box", "public": true}},
		{"off", []string{"vm-ubuntu-desktop", "-f", box, "--public=false"}, map[string]any{"id": "box", "public": false}},
		{"as the file says", []string{"vm-ubuntu", "-f", on, "--public=true"}, map[string]any{"id": "box", "public": true}},
		{"the file's alone", []string{"vm-ubuntu", "-f", on}, map[string]any{"id": "box", "public": true}},
		{"beside the private address", []string{"vm-ubuntu", "-f", box, "--public=false", "--private-address", "172.16.0.12"},
			map[string]any{"id": "box", "public": false, "privateAddress": "172.16.0.12"}},
	} {
		f := newFakeAPI(t)
		if err := cmdCreate(c.args); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		w := writesOf(f)
		if len(w) != 1 || w[0].method != "POST" || w[0].path != "/v1/workloads/"+c.args[0] {
			t.Fatalf("%s: sent %v", c.name, w)
		}
		if got := bodyOf(t, w[0]); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: sent %v, want %v", c.name, got, c.want)
		}
	}

	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"another than the file": {[]string{"vm-ubuntu", "-f", on, "--public=false"}, `on.json says "public": true and --public says false: change one of them`},
		"a value after a space": {[]string{"vm-ubuntu", "--public", "false", "-f", box}, `"false" is left over: a yes-or-no flag takes its value after =, e.g. --public=false`},
		"on an app":             {[]string{"pod", "-f", web, "--public=true"}, publicOnMachines},
		"on a browser id":       {[]string{"browser", "--id", "b", "--public=false"}, publicOnMachines},
	} {
		f := newFakeAPI(t)
		err := cmdCreate(c.args)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", name, err, c.says)
		}
		if w := writesOf(f); len(w) != 0 {
			t.Errorf("%s: sent %v", name, w)
		}
	}
}

// set sends --public in the machine's vm block, beside what the file holds
// there, and nothing when it isn't given.
func TestSetMachinePublic(t *testing.T) {
	dir := t.TempDir()
	mem := filepath.Join(dir, "mem.json")
	_ = os.WriteFile(mem, []byte(`{"vm":{"memory":"2Gi"}}`), 0o600)
	off := filepath.Join(dir, "off.json")
	_ = os.WriteFile(off, []byte(`{"vm":{"public":false}}`), 0o600)

	for _, c := range []struct {
		name string
		args []string
		want map[string]any
	}{
		{"on", []string{"box", "--public=true"}, map[string]any{"vm": map[string]any{"public": true}}},
		{"off", []string{"box", "--public=false"}, map[string]any{"vm": map[string]any{"public": false}}},
		{"beside the file", []string{"box", "-f", mem, "--public=false"}, map[string]any{"vm": map[string]any{"memory": "2Gi", "public": false}}},
		{"the file alone", []string{"box", "-f", mem}, map[string]any{"vm": map[string]any{"memory": "2Gi"}}},
		{"beside the cores", []string{"box", "--cores", "2", "--public=false"}, map[string]any{"vm": map[string]any{"cpus": float64(2), "public": false}}},
		{"as the file says", []string{"box", "-f", off, "--public=false"}, map[string]any{"vm": map[string]any{"public": false}}},
	} {
		f := newFakeAPI(t)
		f.answers["GET /v1/workspace"] = answerJSON(publicWorkspace)
		if err := cmdSet(c.args); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		w := writesOf(f)
		if len(w) != 1 || w[0].method != "PATCH" || w[0].path != "/v1/workloads/box" {
			t.Fatalf("%s: sent %v", c.name, w)
		}
		if got := bodyOf(t, w[0]); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: sent %v, want %v", c.name, got, c.want)
		}
	}

	for name, c := range map[string]struct {
		args []string
		says string
	}{
		"another than the file": {[]string{"box", "-f", off, "--public=true"}, `off.json says "public": false and --public says true: change one of them`},
		"a value after a space": {[]string{"box", "--public", "false"}, `"false" is left over: a yes-or-no flag takes its value after =, e.g. --public=false`},
		"on an app":             {[]string{"web", "--public=false"}, publicOnMachines},
		"on an app with cores":  {[]string{"web", "--public=true", "--dedicated-cores"}, publicOnMachines},
	} {
		f := newFakeAPI(t)
		f.answers["GET /v1/workspace"] = answerJSON(publicWorkspace)
		err := cmdSet(c.args)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", name, err, c.says)
		}
		if w := writesOf(f); len(w) != 0 {
			t.Errorf("%s: sent %v", name, w)
		}
	}
}

// The API's refusals of a public address come in its words, with no step
// added and no retry; each is a 409, exit 4.
func TestPublicRefusalsInTheAPIsWords(t *testing.T) {
	box := filepath.Join(t.TempDir(), "box.json")
	_ = os.WriteFile(box, []byte(`{"id":"box"}`), 0o600)
	for _, c := range []struct {
		code, msg string
		create    bool
	}{
		{"public_switch_off", "The public address switch isn't on for this cluster yet.", false},
		{"public_address_none_left", "No public addresses are left here. Try again later.", true},
		{"public_address_cap", "This account has all the public addresses it can hold.", false},
		{"public_ports_taken", "Ports 7000-7010 of group stream are in use elsewhere. Remove the group or try again later.", false},
	} {
		f := newFakeAPI(t)
		f.answers["GET /v1/workspace"] = answerJSON(publicWorkspace)
		body := `{"error":"` + c.msg + `","code":"` + c.code + `"}`
		f.answers["POST /v1/workloads/vm-ubuntu"] = answerStatus(409, body)
		f.answers["PATCH /v1/workloads/box"] = answerStatus(409, body)
		var err error
		if c.create {
			err = cmdCreate([]string{"vm-ubuntu", "-f", box, "--public=true"})
		} else {
			flag := "--public=true"
			if c.code == "public_switch_off" {
				flag = "--public=false"
			}
			err = cmdSet([]string{"box", flag})
		}
		err = privateNext(machineNext(billingNext(networkNext(engineNext(err)))))
		var p *problem
		if !asProblem(err, &p) {
			t.Fatalf("%s: %v", c.code, err)
		}
		if p.Code != c.code || p.Msg != c.msg || p.Next != "" {
			t.Errorf("%s: %q (code %q, next %q)", c.code, err, p.Code, p.Next)
		}
		if got := exitCode(err); got != 4 {
			t.Errorf("%s: exits %d, want 4", c.code, got)
		}
		if w := writesOf(f); len(w) != 1 {
			t.Errorf("%s: sent %v, want one write", c.code, w)
		}
	}
}

// ls, connect and status ID show a machine's public setting and its own
// public address; nothing where the API says nothing, nor on an app.
func TestPublicShown(t *testing.T) {
	f := newFakeAPI(t)
	f.answers["GET /v1/workspace"] = answerJSON(publicWorkspace)
	f.answers["GET /v1/status"] = answerJSON(`{"workloads":[
		{"id":"box","type":"vm-ubuntu","phase":"Running","ready":true,"addresses":{"public":{"host":"203.0.113.34","mode":"dedicated","ssh":{"port":22}}}},
		{"id":"shut","type":"vm-ubuntu","phase":"Running","ready":true,"addresses":{}},
		{"id":"old","type":"vm-ubuntu","phase":"Running","ready":true},
		{"id":"web","type":"pod","phase":"Running","ready":true}]}`)
	for _, id := range []string{"box", "shut", "old"} {
		f.answers["POST /v1/workloads/"+id+"/connect"] = answerJSON(`{"tool":"terminal","type":"vm-ubuntu"}`)
	}
	want := map[string][2]any{
		"box":  {true, "203.0.113.34"},
		"shut": {false, nil},
		"old":  {nil, nil},
		"web":  {nil, nil},
	}

	out, _, err := captured(t, func() error { return cmdList(nil) })
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][2]any{}
	for _, raw := range printed(t, out)["resources"].([]any) {
		m := raw.(map[string]any)
		got[m["id"].(string)] = [2]any{m["public"], m["publicAddress"]}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ls: %v, want %v", got, want)
	}

	for _, id := range []string{"box", "shut", "old"} {
		out, _, err := captured(t, func() error { return cmdConnect([]string{id}) })
		if err != nil {
			t.Fatal(err)
		}
		m := printed(t, out)
		if g := [2]any{m["public"], m["publicAddress"]}; g != want[id] {
			t.Errorf("connect %s: %v, want %v", id, g, want[id])
		}
	}

	for id := range want {
		f.seen = nil
		out, _, err := captured(t, func() error { return cmdStatus([]string{id}) })
		if err != nil {
			t.Fatal(err)
		}
		m := printed(t, out)
		if g := [2]any{m["public"], m["publicAddress"]}; g != want[id] {
			t.Errorf("status %s: %v, want %v", id, g, want[id])
		}
		if read := f.last("GET", "/v1/workspace") != nil; read != (id != "web") {
			t.Errorf("status %s: read the workspace %v", id, read)
		}
	}

	// A failed read of the settings leaves status as the API answered it.
	f.answers["GET /v1/workspace"] = answerStatus(500, `{"error":"down"}`)
	out, _, err = captured(t, func() error { return cmdStatus([]string{"box"}) })
	if err != nil {
		t.Fatal(err)
	}
	if m := printed(t, out); m["public"] != nil || m["id"] != "box" {
		t.Errorf("status box, settings unread: %v", m)
	}
}

// whoami prints the workspace's publicSwitch and publicDefault where the API
// answers them (0.97), and neither from an older one.
func TestWhoamiPublicSettings(t *testing.T) {
	f := newFakeAPI(t)
	f.answers["GET /v1/workspace"] = answerJSON(`{"name":"ws","plan":"pro","publicSwitch":false,"publicDefault":true}`)
	out, _, err := captured(t, cmdWhoamiNoArgs)
	if err != nil {
		t.Fatal(err)
	}
	if m := printed(t, out); m["publicSwitch"] != false || m["publicDefault"] != true {
		t.Errorf("whoami: %v", m)
	}
	f.answers["GET /v1/workspace"] = answerJSON(`{"name":"ws","plan":"pro"}`)
	out, _, err = captured(t, cmdWhoamiNoArgs)
	if err != nil {
		t.Fatal(err)
	}
	if m := printed(t, out); m["publicSwitch"] != nil || m["publicDefault"] != nil {
		t.Errorf("whoami from an older API: %v", m)
	}
}

// A machine made before API 0.97 reads public: true with nothing stored, and
// --public=true alone changes nothing there: the usage and the README name
// the route that does (off, then on) and where the switch is read.
func TestPublicOnAnOlderMachineDocumented(t *testing.T) {
	if !strings.Contains(usage, "--public=false, then") {
		t.Error("usage: set --public names no off-then-on route for a machine made before 0.97")
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"`set ID --public=false`", "then `set ID --public=true`", "`publicSwitch`\n(`whoami`)"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README lacks %q", want)
		}
	}
}
