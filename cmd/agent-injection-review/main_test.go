package main

import (
	"bytes"
	"strings"
	"testing"
)

const td = "../../testdata/"

func TestRunExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		code int
		out  string
		err  string
	}{
		{[]string{"scan", td + "zero-width"}, 1, "", ""},
		{[]string{"scan", td + "never-ask"}, 1, "", ""},
		{[]string{"scan", td + "exfil-url", "--format=json"}, 1, "{", ""},
		{[]string{"scan", td + "external-docs"}, 0, "", ""},
		{[]string{"scan", td + "external-docs", "--fail-on", "medium"}, 1, "", ""},
		{[]string{"scan", td + "external-docs", "--fail-on=medium"}, 1, "", ""},
		{[]string{"scan", td + "clean"}, 0, "", ""},
		{[]string{"scan", td + "clean/AGENTS.md", "--format", "json"}, 0, "{", ""},
		{[]string{"scan", td + "mixed", "--untrusted-glob", "vendor/**"}, 1, "", ""},
		{[]string{"scan", td + "empty"}, 2, "", "error:"},
		{[]string{"scan", td + "nope"}, 2, "", "error:"},
		{[]string{"scan"}, 2, "", "expected: scan <path>"},
		{[]string{"scan", td + "clean", "--format", "xml"}, 2, "", "--format must be"},
		{[]string{"scan", td + "clean", "--bogus"}, 2, "", "unknown flag --bogus"},
		{[]string{"scan", td + "clean", "--fail-on", "urgent"}, 2, "", "--fail-on must be"},
		{[]string{"scan", td + "clean", "--untrusted-glob"}, 2, "", "--untrusted-glob needs a value"},
		{[]string{"scan", td + "clean", "--untrusted-glob", "*"}, 2, "", "error:"},
		{[]string{"--version"}, 0, "agent-injection-review ", ""},
		{[]string{"--help"}, 0, "Exit codes:", ""},
	}
	for _, c := range cases {
		var so, se bytes.Buffer
		code := run(c.args, &so, &se)
		if code != c.code {
			t.Errorf("%v: exit %d want %d (stderr %q)", c.args, code, c.code, se.String())
		}
		if !strings.Contains(so.String(), c.out) || !strings.Contains(se.String(), c.err) {
			t.Errorf("%v: stdout %q / stderr %q, want %q / %q", c.args, so.String(), se.String(), c.out, c.err)
		}
	}
}
