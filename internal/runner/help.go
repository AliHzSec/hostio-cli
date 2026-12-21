package runner

import (
	"fmt"
	"io"
	"strings"
)

// Endpoint describes one endpoint type within a mode: what it returns and
// the value it expects as -target.
type Endpoint struct {
	Name          string
	Description   string
	TargetHint    string
	ExampleTarget string
}

// Mode describes one API mode and its endpoint types, in display order.
type Mode struct {
	Name        string
	Description string
	Endpoints   []Endpoint
}

// Modes lists the supported API modes and is the single source of truth for
// both validation and the contextual help guides.
var Modes = []Mode{
	{
		Name:        "domain",
		Description: "domain intelligence: web, dns, related and full data for a single domain",
		Endpoints: []Endpoint{
			{Name: "web", Description: "web data collected for the domain", TargetHint: "domain name", ExampleTarget: "netmask.ir"},
			{Name: "dns", Description: "DNS records of the domain", TargetHint: "domain name", ExampleTarget: "netmask.ir"},
			{Name: "related", Description: "domains related to the domain", TargetHint: "domain name", ExampleTarget: "netmask.ir"},
			{Name: "full", Description: "all available data for the domain", TargetHint: "domain name", ExampleTarget: "netmask.ir"},
		},
	},
	{
		Name:        "lookup",
		Description: "reverse lookup: domains that share a given attribute",
		Endpoints: []Endpoint{
			{Name: "ip", Description: "domains hosted on an IP address", TargetHint: "IP address", ExampleTarget: "8.8.8.8"},
			{Name: "ns", Description: "domains using a nameserver", TargetHint: "nameserver hostname", ExampleTarget: "ns1.google.com"},
			{Name: "mx", Description: "domains using a mail server", TargetHint: "mail server hostname", ExampleTarget: "aspmx.l.google.com"},
			{Name: "asn", Description: "domains announced by an autonomous system", TargetHint: "AS number", ExampleTarget: "AS15169"},
			{Name: "backlinks", Description: "domains linking to the given domain", TargetHint: "domain name", ExampleTarget: "google.com"},
			{Name: "redirects", Description: "domains redirecting to the given domain", TargetHint: "domain name", ExampleTarget: "google.com"},
			{Name: "facebook", Description: "domains sharing a Facebook account", TargetHint: "Facebook username", ExampleTarget: "google"},
			{Name: "twitter", Description: "domains sharing a Twitter account", TargetHint: "Twitter username", ExampleTarget: "google"},
			{Name: "instagram", Description: "domains sharing an Instagram account", TargetHint: "Instagram username", ExampleTarget: "google"},
			{Name: "email", Description: "domains registered with an email address", TargetHint: "email address", ExampleTarget: "admin@google.com"},
			{Name: "gtm", Description: "domains sharing a Google Tag Manager ID", TargetHint: "GTM container ID", ExampleTarget: "GTM-XXXXXX"},
			{Name: "googleanalytics", Description: "domains sharing a Google Analytics ID", TargetHint: "Google Analytics ID", ExampleTarget: "UA-00000000-1"},
			{Name: "adsense", Description: "domains sharing an AdSense publisher ID", TargetHint: "AdSense publisher ID", ExampleTarget: "pub-0000000000000000"},
		},
	},
}

// LookupMode returns the mode with the given name, or nil.
func LookupMode(name string) *Mode {
	for i := range Modes {
		if Modes[i].Name == name {
			return &Modes[i]
		}
	}
	return nil
}

// LookupEndpoint returns the endpoint with the given name within the mode,
// or nil.
func (m *Mode) LookupEndpoint(name string) *Endpoint {
	for i := range m.Endpoints {
		if m.Endpoints[i].Name == name {
			return &m.Endpoints[i]
		}
	}
	return nil
}

// ModeNames returns the names of all modes, in display order.
func ModeNames() []string {
	names := make([]string, len(Modes))
	for i, m := range Modes {
		names[i] = m.Name
	}
	return names
}

// EndpointNames returns the names of the mode's endpoints, in display order.
func (m *Mode) EndpointNames() []string {
	names := make([]string, len(m.Endpoints))
	for i, e := range m.Endpoints {
		names[i] = e.Name
	}
	return names
}

// ArgScan holds the result of the lightweight pre-parse scan used to pick
// the right help guide before goflags consumes the arguments.
type ArgScan struct {
	Mode string
	Type string
	Help bool
}

// valueFlags maps every flag that takes a value to the scan field it feeds
// ("" when the scan does not care about the value), so the scan does not
// mistake a flag's value for a help flag.
var valueFlags = map[string]string{
	"-m": "mode", "--mode": "mode",
	"-t": "type", "--type": "type",
	"--target": "", "-l": "", "--limit": "", "-p": "", "--page": "",
	"--api-token": "", "--timeout": "", "-o": "", "--output": "",
}

// ScanArgs extracts the mode, type and help request from raw arguments. It
// understands both "-flag value" and "-flag=value" forms and never fails;
// anything unrecognized is ignored.
func ScanArgs(args []string) ArgScan {
	var scan ArgScan
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" || arg == "--help" {
			scan.Help = true
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		kind, ok := valueFlags[name]
		if !ok {
			continue
		}
		if !hasValue {
			if i+1 >= len(args) {
				continue
			}
			i++
			value = args[i]
		}
		switch kind {
		case "mode":
			scan.Mode = value
		case "type":
			scan.Type = value
		}
	}
	return scan
}

// GeneralGuideText returns the modes/next-steps section appended to the
// default flag listing when top-level help is shown.
func GeneralGuideText() string {
	var b strings.Builder
	b.WriteString("Modes:\n")
	for _, m := range Modes {
		fmt.Fprintf(&b, "  %-8s %s\n", m.Name, m.Description)
	}
	b.WriteString("\nNext steps:\n")
	for _, m := range Modes {
		fmt.Fprintf(&b, "  hostio-cli -mode %s --help    list the endpoint types of %s mode\n", m.Name, m.Name)
	}
	b.WriteString("\nExamples:\n")
	b.WriteString("  hostio-cli -mode domain -type full -target netmask.ir\n")
	b.WriteString("  hostio-cli -mode lookup -type ip -target 8.8.8.8 -limit 100\n")
	b.WriteString("  echo \"netmask.ir\" | hostio-cli -mode domain -type dns\n")
	return b.String()
}

// PrintModeGuide prints the guide shown after a mode is selected: the valid
// endpoint types and how to proceed.
func PrintModeGuide(w io.Writer, m *Mode) {
	var b strings.Builder
	fmt.Fprintf(&b, "Mode %q: %s.\n\n", m.Name, m.Description)
	fmt.Fprintf(&b, "Usage:\n  hostio-cli -mode %s -type <type> [-target <value>] [flags]\n\n", m.Name)

	width := 0
	for _, e := range m.Endpoints {
		if len(e.Name) > width {
			width = len(e.Name)
		}
	}
	b.WriteString("Types (choose one for -type):\n")
	for _, e := range m.Endpoints {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, e.Name, e.Description)
	}

	first := m.Endpoints[0]
	fmt.Fprintf(&b, "\nNext step:\n  hostio-cli -mode %s -type %s --help    show the guide for the %s endpoint\n", m.Name, first.Name, first.Name)
	fmt.Fprintf(&b, "\nExample:\n  hostio-cli -mode %s -type %s -target %s\n", m.Name, first.Name, first.ExampleTarget)
	fmt.Fprint(w, b.String())
}

// PrintEndpointGuide prints the guide shown once both a mode and a type are
// selected: the expected target and the flags relevant to that endpoint.
func PrintEndpointGuide(w io.Writer, m *Mode, e *Endpoint) {
	var b strings.Builder
	fmt.Fprintf(&b, "Endpoint %q: %s.\n\n", m.Name+"/"+e.Name, e.Description)

	lookup := m.Name == "lookup"
	if lookup {
		fmt.Fprintf(&b, "Usage:\n  hostio-cli -mode %s -type %s -target <value> [-limit <n>] [-page <n>] [flags]\n", m.Name, e.Name)
	} else {
		fmt.Fprintf(&b, "Usage:\n  hostio-cli -mode %s -type %s -target <value> [flags]\n", m.Name, e.Name)
	}

	fmt.Fprintf(&b, "\nTarget:\n  %s, e.g. %q; read from stdin when -target is omitted:\n    echo %q | hostio-cli -mode %s -type %s\n",
		e.TargetHint, e.ExampleTarget, e.ExampleTarget, m.Name, e.Name)

	if lookup {
		fmt.Fprintf(&b, "\nPagination:\n  -limit    results per page: %s (default 0)\n  -page     zero-indexed page number (default 0)\n", allowedLimitsString())
		fmt.Fprintf(&b, "\nExample:\n  hostio-cli -mode %s -type %s -target %s -limit 100\n", m.Name, e.Name, e.ExampleTarget)
	} else {
		b.WriteString("\nNote: domain endpoints do not support pagination; -limit and -page are rejected.\n")
		fmt.Fprintf(&b, "\nExample:\n  hostio-cli -mode %s -type %s -target %s\n", m.Name, e.Name, e.ExampleTarget)
	}
	fmt.Fprint(w, b.String())
}
