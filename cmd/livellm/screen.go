package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// A Windows machine's screen server: what the console shows the desktop
// through when the machine's GPU draws it. Every Windows machine made on
// LiveLLM API 0.103.7 or newer has it; `screen-server ID` reads its state,
// `screen-server install ID` puts it on a machine made before it (or tries a
// failed install again). Nothing restarts.

// screenClient waits past the API's hold on an install (about 45 s) and a
// slow machine's answer to a read.
var screenClient = longClient(3 * time.Minute)

func cmdScreenServer(args []string) error {
	if len(args) > 0 && args[0] == "install" {
		return cmdScreenServerInstall(args[1:])
	}
	id, rest, err := needArg(args, "machine")
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		return fmt.Errorf("livellm screen-server %s takes nothing more; to install it: livellm screen-server install %s", id, id)
	}
	out, err := screenCall("GET", id)
	if err != nil {
		return err
	}
	return print(withScreenSummary(id, out))
}

func cmdScreenServerInstall(args []string) error {
	id, rest, err := needArg(args, "machine")
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		return fmt.Errorf("livellm screen-server install %s takes nothing more", id)
	}
	out, err := screenCall("POST", id)
	if err != nil {
		return err
	}
	out = withScreenSummary(id, out)
	out["next"] = "livellm screen-server " + id + " shows how it goes (an install takes a few minutes)"
	return print(out)
}

func screenCall(method, id string) (map[string]any, error) {
	raw, _, err := sendWith(screenClient, method, "/v1/workloads/"+url.PathEscape(id)+"/screen-server", nil)
	if err != nil {
		return nil, screenErr(err)
	}
	out := map[string]any{}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("LiveLLM answered something unexpected: %w", err)
		}
	}
	return out, nil
}

var screenWords = map[string]struct{ say, next string }{
	"working":     {"The screen server works.", ""},
	"installing":  {"Installing the screen server.", ""},
	"failed":      {"The screen server didn't install.", "livellm screen-server install %s tries again"},
	"none":        {"No screen server on this machine.", "livellm screen-server install %s"},
	"unsupported": {"Not a Windows machine: its screen needs no server.", ""},
}

// withScreenSummary adds "summary" (the state in words, with its detail)
// and, where something is to be done, "next".
func withScreenSummary(id string, out map[string]any) map[string]any {
	if out == nil {
		out = map[string]any{}
	}
	state, _ := out["state"].(string)
	detail, _ := out["detail"].(string)
	w, ok := screenWords[state]
	say := w.say
	if !ok {
		say = "The screen server's state isn't known right now."
	}
	if detail != "" {
		say = strings.TrimSuffix(say, ".") + ": " + detail
	}
	out["summary"] = say
	if w.next != "" {
		out["next"] = fmt.Sprintf(w.next, id)
	}
	return out
}

// screenErr: the router's 404 (an API without the route) is said as such;
// the API's own refusals (no such machine, stopped, unreachable, not
// Windows) keep its words.
func screenErr(err error) error {
	var p *problem
	if !asProblem(err, &p) {
		return err
	}
	if p.Status == 404 && strings.HasPrefix(p.Msg, "404 page not found") {
		return &problem{Status: 404, Msg: "The screen server isn't available on this server.", Next: "it needs LiveLLM API 0.103.7 or newer"}
	}
	return err
}
