package main

import (
	"fmt"
	"os"
	"strings"
)

// The node-port range a mirrored port group's numbers come from, and the
// numbers in it this workspace holds (its port groups', with the machine and
// group, and the other ports its resources publish). A Static group names
// free numbers inside it; numbers other workspaces hold are never listed,
// and naming one is refused at save (group_ports_taken).

func cmdNodePorts(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("livellm node-ports takes nothing more")
	}
	var out map[string]any
	if err := call("GET", "/v1/node-ports", nil, &out); err != nil {
		var p *problem
		if asProblem(err, &p) && p.Status == 404 && strings.HasPrefix(p.Msg, "404 page not found") {
			return &problem{Status: 404, Msg: "The port range isn't available on this server.", Next: "it needs LiveLLM API 0.103.7 or newer"}
		}
		return err
	}
	if err := print(out); err != nil {
		return err
	}
	if list, _ := out["inUse"].([]any); len(list) == 0 {
		fmt.Fprintln(os.Stderr, "no numbers in use in this workspace")
	}
	return nil
}
