package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/AliHzSec/hostio-cli/internal/logger"
	"github.com/AliHzSec/hostio-cli/internal/runner"
	"github.com/AliHzSec/hostio-cli/pkg/banner"
	"github.com/projectdiscovery/goflags"
)

const version = "1.0.0"

func main() {
	opts := &runner.Options{}

	var (
		versionFlag bool
		noColor     bool
	)

	flagSet := goflags.NewFlagSet()
	flagSet.SetDescription("hostio-cli is a command line client for the host.io API: domain intelligence (web, dns, related, full) and reverse domain lookups (ip, ns, mx, asn, backlinks, redirects, social handles, email, gtm, googleanalytics, adsense).")

	// INPUT
	flagSet.CreateGroup("INPUT", "Input",
		flagSet.StringVarP(&opts.Mode, "mode", "m", "", "API mode to use: domain or lookup"),
		flagSet.StringVarP(&opts.Type, "type", "t", "", "endpoint type within the selected mode (domain: web, dns, related, full; lookup: ip, ns, mx, asn, backlinks, redirects, facebook, twitter, instagram, email, gtm, googleanalytics, adsense)"),
		flagSet.StringVar(&opts.Target, "target", "", "value to analyze (e.g. netmask.ir, 8.8.8.8, AS15169, admin@google.com); read from stdin when omitted"),
	)

	// PAGINATION
	flagSet.CreateGroup("PAGINATION", "Pagination (lookup mode only)",
		flagSet.IntVarP(&opts.Limit, "limit", "l", 0, "number of results to return: 0, 1, 5, 10, 25, 100, 250 or 1000"),
		flagSet.IntVarP(&opts.Page, "page", "p", 0, "zero-indexed page number (limit=50&page=5 starts at offset 250)"),
	)

	// CONFIGURATION
	flagSet.CreateGroup("CONFIGURATION", "Configuration",
		flagSet.StringVar(&opts.APIToken, "api-token", "", "host.io API token (overrides HOSTIO_API_TOKEN env var and config file)"),
		flagSet.IntVar(&opts.Timeout, "timeout", 5, "seconds to wait per request before timing out"),
	)

	// OUTPUT
	flagSet.CreateGroup("OUTPUT", "Output",
		flagSet.StringVarP(&opts.Output, "output", "o", "", "file to save the raw JSON output to"),
		flagSet.BoolVarP(&opts.Silent, "silent", "s", false, "suppress log output"),
		flagSet.BoolVarP(&noColor, "no-color", "nc", false, "disable color in log output"),
		flagSet.BoolVar(&versionFlag, "version", false, "display the current version"),
	)

	// Contextual help: when -h/--help is combined with a mode (and
	// optionally a type), print the guide for the next step instead of the
	// full flag listing. The scan runs before goflags.Parse because goflags
	// handles -h itself with a flat dump of every flag.
	scan := runner.ScanArgs(os.Args[1:])
	if scan.Help {
		printHelpGuide(flagSet, scan)
		return
	}

	// A bare invocation gets the same top-level guide as -h. goflags only
	// prints its usage when os.Args itself contains -h, so append it before
	// handing "-h" to Parse, which prints the usage and exits 0.
	if len(os.Args) == 1 {
		flagSet.SetCustomHelpText(runner.GeneralGuideText())
		os.Args = append(os.Args, "-h")
		_ = flagSet.Parse([]string{"-h"}...)
		return
	}

	if err := flagSet.Parse(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	// Track explicitly passed flags: domain mode must reject -limit/-page
	// instead of silently ignoring them, and a CLI-provided token takes
	// precedence over the environment variable and the config file.
	flagSet.CommandLine.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "limit", "l":
			opts.LimitSet = true
		case "page", "p":
			opts.PageSet = true
		case "api-token":
			opts.TokenSet = true
		}
	})

	logger.Silent = opts.Silent
	logger.NoColor = noColor

	if versionFlag {
		fmt.Printf("hostio-cli %s\n", version)
		return
	}

	// Guide the user to the next step instead of failing when the
	// invocation stops mid-way: a mode without a type lists the valid
	// types, and a mode/type pair without a target (and nothing piped via
	// stdin) shows the endpoint guide.
	if mode := runner.LookupMode(opts.Mode); mode != nil {
		if opts.Type == "" {
			runner.PrintModeGuide(os.Stdout, mode)
			return
		}
		if endpoint := mode.LookupEndpoint(opts.Type); endpoint != nil && opts.Target == "" && !runner.StdinPiped() {
			runner.PrintEndpointGuide(os.Stdout, mode, endpoint)
			return
		}
	}

	if !opts.Silent {
		banner.Print()
	}

	if err := runner.Validate(opts); err != nil {
		logger.Fatalf("Validation error: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := runner.New(opts).Run(ctx); err != nil {
		if ctx.Err() != nil {
			logger.Warning("Interrupted, shutting down...")
			os.Exit(1)
		}
		logger.Fatalf("%v", err)
	}
}

// printHelpGuide prints the help that matches how far the invocation got:
// the endpoint guide when a type is known, the mode's type listing when only
// a mode is known, and otherwise the default flag listing extended with the
// modes overview. The last case delegates to goflags' own usage, which exits
// the process after printing.
func printHelpGuide(flagSet *goflags.FlagSet, scan runner.ArgScan) {
	mode := runner.LookupMode(scan.Mode)
	if mode == nil {
		flagSet.SetCustomHelpText(runner.GeneralGuideText())
		_ = flagSet.Parse(os.Args[1:]...)
		return
	}
	if scan.Type == "" {
		runner.PrintModeGuide(os.Stdout, mode)
		return
	}
	if endpoint := mode.LookupEndpoint(scan.Type); endpoint != nil {
		runner.PrintEndpointGuide(os.Stdout, mode, endpoint)
		return
	}
	runner.PrintModeGuide(os.Stdout, mode)
}
