package runner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/AliHzSec/hostio-cli/internal/client"
	"github.com/AliHzSec/hostio-cli/internal/logger"
)

const EnvAPIToken = "HOSTIO_API_TOKEN"

type Options struct {
	Mode   string
	Type   string
	Target string

	Limit    int
	Page     int
	LimitSet bool
	PageSet  bool

	APIToken string
	TokenSet bool

	Output  string
	Timeout int
	Silent  bool
}

var modeTypes = map[string][]string{
	"domain": {"web", "dns", "related", "full"},
	"lookup": {"ip", "ns", "mx", "asn", "backlinks", "redirects", "facebook", "twitter", "instagram", "email", "gtm", "googleanalytics", "adsense"},
}

var allowedLimits = map[int]bool{
	0: true, 1: true, 5: true, 10: true, 25: true, 100: true, 250: true, 1000: true,
}

func allowedLimitsString() string {
	values := make([]int, 0, len(allowedLimits))
	for v := range allowedLimits {
		values = append(values, v)
	}
	sort.Ints(values)
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

func Validate(opts *Options) error {
	types, ok := modeTypes[opts.Mode]
	if opts.Mode == "" {
		return fmt.Errorf("-mode is required (domain or lookup)")
	}
	if !ok {
		return fmt.Errorf("invalid -mode %q: must be one of: domain, lookup", opts.Mode)
	}

	if opts.Type == "" {
		return fmt.Errorf("-type is required for -mode %s (one of: %s)", opts.Mode, strings.Join(types, ", "))
	}
	valid := false
	for _, t := range types {
		if opts.Type == t {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid -type %q for -mode %s: must be one of: %s", opts.Type, opts.Mode, strings.Join(types, ", "))
	}

	if !allowedLimits[opts.Limit] {
		return fmt.Errorf("invalid -limit %d: must be one of: %s", opts.Limit, allowedLimitsString())
	}
	if opts.Page < 0 {
		return fmt.Errorf("invalid -page %d: must be 0 or greater", opts.Page)
	}

	if opts.Mode == "domain" && (opts.LimitSet || opts.PageSet) {
		return fmt.Errorf("-limit and -page are only supported in lookup mode; the domain endpoints do not support pagination")
	}

	if opts.Timeout <= 0 {
		return fmt.Errorf("invalid -timeout %d: must be greater than 0", opts.Timeout)
	}
	return nil
}

type Runner struct {
	opts *Options
}

func New(opts *Options) *Runner {
	return &Runner{opts: opts}
}

func (r *Runner) Run(ctx context.Context) error {
	token, err := r.resolveToken()
	if err != nil {
		return err
	}

	target, err := r.resolveTarget()
	if err != nil {
		return err
	}

	endpoint := buildURL(r.opts, target)

	logger.Infof("Requesting mode=%s type=%s target=%s", r.opts.Mode, r.opts.Type, target)
	if r.opts.Mode == "lookup" {
		logger.Infof("Pagination limit=%d page=%d", r.opts.Limit, r.opts.Page)
	}

	c := client.New(token, time.Duration(r.opts.Timeout)*time.Second)
	body, err := c.Get(ctx, endpoint)
	if err != nil {
		return err
	}

	if err := writeOutput(os.Stdout, body); err != nil {
		return fmt.Errorf("writing to stdout: %w", err)
	}

	if r.opts.Output != "" {
		if err := os.WriteFile(r.opts.Output, body, 0o644); err != nil {
			return fmt.Errorf("writing output file: %w", err)
		}
		logger.Successf("Output saved to %s", r.opts.Output)
	}
	return nil
}

// resolveToken applies the precedence: -api-token flag, then the
// HOSTIO_API_TOKEN environment variable, then the config file. goflags
// merges values from ~/.config/hostio-cli/config.yaml into opts before
// this runs, so a config-provided token already lives in opts.APIToken.
func (r *Runner) resolveToken() (string, error) {
	if r.opts.TokenSet {
		return r.opts.APIToken, nil
	}
	if token := os.Getenv(EnvAPIToken); token != "" {
		return token, nil
	}
	if r.opts.APIToken != "" {
		return r.opts.APIToken, nil
	}
	return "", fmt.Errorf("no API token provided: pass -api-token, set the %s environment variable, or set api-token in ~/.config/hostio-cli/config.yaml", EnvAPIToken)
}

// resolveTarget returns the -target value, falling back to the first
// non-empty line of stdin when data is being piped in.
func (r *Runner) resolveTarget() (string, error) {
	if r.opts.Target != "" {
		return r.opts.Target, nil
	}

	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", fmt.Errorf("checking stdin: %w", err)
	}
	if stat.Mode()&os.ModeCharDevice != 0 {
		return "", errors.New("no target provided: pass -target or pipe a value via stdin (e.g. echo \"google.com\" | hostio-cli -mode domain -type full)")
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			return line, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("reading stdin: %w", err)
	}
	return "", errors.New("no target provided: stdin was empty")
}

func buildURL(opts *Options, target string) string {
	escaped := url.PathEscape(target)
	if opts.Mode == "domain" {
		return fmt.Sprintf("%s/api/%s/%s", client.BaseURL, opts.Type, escaped)
	}
	query := url.Values{}
	query.Set("limit", strconv.Itoa(opts.Limit))
	query.Set("page", strconv.Itoa(opts.Page))
	return fmt.Sprintf("%s/api/domains/%s/%s?%s", client.BaseURL, opts.Type, escaped, query.Encode())
}

// writeOutput writes the raw API response as-is, appending a trailing
// newline when the body lacks one so terminal output stays readable.
func writeOutput(w *os.File, body []byte) error {
	if _, err := w.Write(body); err != nil {
		return err
	}
	if len(body) > 0 && body[len(body)-1] != '\n' {
		_, err := w.Write([]byte("\n"))
		return err
	}
	return nil
}
