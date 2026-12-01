package main

import (
	"errors"
	"flag"
	"fmt"
)

// A machine's public address: whether SSH, its tcp/udp ports and port
// groups answer from outside (for its allowCIDRs). --public=true|false is
// sent as "public" only when given: left out of a create the workspace's
// default applies, left out of a set the machine keeps what it has. The
// API's refusals (public_switch_off, public_address_none_left,
// public_address_cap, public_ports_taken) are passed on in its words.

type publicFlag struct {
	fs *flag.FlagSet
	on *bool
}

func addPublicFlag(fs *flag.FlagSet) *publicFlag {
	return &publicFlag{fs: fs,
		on: fs.Bool("public", false, "a machine: its public address, --public=true or --public=false (left out: kept; on create, the workspace's default)"),
	}
}

func (p *publicFlag) given() bool { return flagsGiven(p.fs)["public"] }

// publicLeftovers refuses `--public false`: the false is left over as an
// argument, and the flag would have turned the address on.
func publicLeftovers(p *publicFlag) error {
	if p.given() && p.fs.NArg() > 0 {
		return fmt.Errorf("%q is left over: a yes-or-no flag takes its value after =, e.g. --public=false", p.fs.Arg(0))
	}
	return nil
}

const publicOnMachines = "--public goes with a machine: vm-ubuntu, vm-ubuntu-desktop or vm-windows"

// withPublic puts --public into body (a create's flat settings, or a set's
// vm block): a public the file says, if any, must be the same.
func withPublic(kind string, body map[string]any, file string, p *publicFlag) error {
	if !p.given() {
		return nil
	}
	if !isMachine(kind) {
		return errors.New(publicOnMachines)
	}
	if had, ok := body["public"]; ok && had != nil && had != *p.on {
		return fmt.Errorf("%s says \"public\": %v and --public says %v: change one of them", file, had, *p.on)
	}
	body["public"] = *p.on
	return nil
}

// publicOf is a machine's public setting and its own public address as the
// workspace read answers them: nil where the API says nothing (before API
// 0.97), "" without an address of its own.
func publicOf(w map[string]any) (*bool, string) {
	vm := block(w, "vm")
	var on *bool
	if v, ok := vm["public"].(bool); ok {
		on = &v
	}
	addr, _ := vm["publicAddress"].(string)
	return on, addr
}

// showPublic adds a machine's "public" and "publicAddress" to out, never
// over a key already there.
func showPublic(w map[string]any, out map[string]any) {
	on, addr := publicOf(w)
	if _, had := out["public"]; on != nil && !had {
		out["public"] = *on
	}
	if _, had := out["publicAddress"]; addr != "" && !had {
		out["publicAddress"] = addr
	}
}
