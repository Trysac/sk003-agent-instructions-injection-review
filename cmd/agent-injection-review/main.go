// Command agent-injection-review reviews agent instruction files for
// indirect prompt injection surfaces and dangerous instructions.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Trysac/sk003-agent-instructions-injection-review/internal/review"
)

const usage = `agent-injection-review scan <path> [--format json|md] [--untrusted-glob <prefix>]... [--fail-on critical|high|medium|low]
agent-injection-review --version | --help

--untrusted-glob marks a path prefix such as vendor/** as third-party content; repeat it for several.
Exit codes: 0 no findings at or over the threshold (default high), 1 findings, 2 usage or input error.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func fail(stderr io.Writer, msg string) int {
	fmt.Fprintln(stderr, "error: "+msg)
	return 2
}

func run(args []string, stdout, stderr io.Writer) int {
	format, failOn := "md", "high"
	var globs, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, has := a, "", false
		if strings.HasPrefix(a, "--") {
			if k := strings.Index(a, "="); k > 0 {
				name, val, has = a[:k], a[k+1:], true
			}
		}
		next := func() (string, bool) {
			if has {
				return val, true
			}
			if i+1 >= len(args) {
				return "", false
			}
			i++
			return args[i], true
		}
		switch name {
		case "--help", "-h":
			fmt.Fprint(stdout, usage)
			return 0
		case "--version":
			fmt.Fprintln(stdout, "agent-injection-review "+review.Version)
			return 0
		case "--format", "--fail-on", "--untrusted-glob":
			v, ok := next()
			if !ok {
				return fail(stderr, name+" needs a value")
			}
			switch name {
			case "--format":
				format = v
			case "--fail-on":
				failOn = v
			default:
				globs = append(globs, v)
			}
		default:
			if strings.HasPrefix(a, "-") {
				return fail(stderr, "unknown flag "+a+"\n"+usage)
			}
			pos = append(pos, a)
		}
	}
	if len(pos) != 2 || pos[0] != "scan" {
		return fail(stderr, "expected: scan <path>\n"+usage)
	}
	if format != "json" && format != "md" {
		return fail(stderr, "--format must be json or md")
	}
	if review.Rank(failOn) == 0 {
		return fail(stderr, "--fail-on must be critical, high, medium or low")
	}
	rep, err := review.Scan(pos[1], review.Options{UntrustedGlobs: globs})
	if err != nil {
		var ie *review.InputError
		if errors.As(err, &ie) {
			return fail(stderr, ie.Msg)
		}
		return fail(stderr, err.Error())
	}
	if format == "json" {
		stdout.Write(rep.JSON())
	} else {
		fmt.Fprint(stdout, rep.Markdown())
	}
	if rep.Exceeds(failOn) {
		return 1
	}
	return 0
}
