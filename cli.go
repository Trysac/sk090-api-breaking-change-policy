package apibreakingchangepolicy

import (
	"fmt"
	"io"
	"strings"
)

const usageText = "usage: api-policy classify <changes-file> [--policy policy.yml] [--format json|md]\n"

type options struct {
	file   string
	policy string
	format string
}

// Run executes the api-policy command line and returns its exit code: 0 when
// there are no findings, 1 when there are findings and 2 on a usage, input or
// I/O error. Files are read through readFile, so Run itself touches neither
// the file system, the network nor the environment.
func Run(args []string, stdout, stderr io.Writer, readFile func(string) ([]byte, error)) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = io.WriteString(stdout, usageText)
		return 0
	}
	opts, err := parseArgs(args)
	if err != nil {
		return fail(stderr, err, true)
	}
	data, err := readFile(opts.file)
	if err != nil {
		return fail(stderr, newError(CodeIO, "cannot read changes file %q", clip(opts.file)), false)
	}
	changes, err := ParseChanges(data)
	if err != nil {
		return fail(stderr, err, false)
	}
	policy := DefaultPolicy()
	if opts.policy != "" {
		policyData, readErr := readFile(opts.policy)
		if readErr != nil {
			return fail(stderr, newError(CodeIO, "cannot read policy file %q", clip(opts.policy)), false)
		}
		parsed, parseErr := ParsePolicy(policyData)
		if parseErr != nil {
			return fail(stderr, parseErr, false)
		}
		policy = parsed
	}
	report := Classify(changes, policy)
	if opts.format == "md" {
		_, _ = io.WriteString(stdout, report.Markdown())
	} else {
		out, jsonErr := report.JSON()
		if jsonErr != nil {
			return fail(stderr, jsonErr, false)
		}
		_, _ = stdout.Write(out)
	}
	return report.ExitCode()
}

func fail(stderr io.Writer, err error, withUsage bool) int {
	fmt.Fprintf(stderr, "api-policy: %s\n", err)
	if withUsage {
		_, _ = io.WriteString(stderr, usageText)
	}
	return 2
}

func parseArgs(args []string) (options, error) {
	opts := options{format: "json"}
	if len(args) == 0 || args[0] != "classify" {
		return opts, newError(CodeUsage, "expected the classify command")
	}
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case name == "--policy" || name == "--format":
			if !hasValue {
				i++
				if i >= len(rest) {
					return opts, newError(CodeUsage, "flag %s needs a value", name)
				}
				value = rest[i]
			}
			if name == "--policy" {
				opts.policy = value
			} else {
				opts.format = value
			}
		case strings.HasPrefix(arg, "-"):
			return opts, newError(CodeUsage, "unknown flag %q", clip(arg))
		case opts.file == "":
			opts.file = arg
		default:
			return opts, newError(CodeUsage, "unexpected extra argument %q", clip(arg))
		}
	}
	if opts.file == "" {
		return opts, newError(CodeUsage, "missing changes file")
	}
	if opts.format != "json" && opts.format != "md" {
		return opts, newError(CodeUsage, "format must be json or md, got %q", clip(opts.format))
	}
	return opts, nil
}
