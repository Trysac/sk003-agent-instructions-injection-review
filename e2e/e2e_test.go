package e2e

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "air")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "air.exe")
	cmd := exec.Command("go", "build", "-o", bin, "../cmd/agent-injection-review")
	if out, err := cmd.CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func run(args ...string) (string, string, int) {
	cmd := exec.Command(bin, args...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return so.String(), se.String(), code
}

const td = "../testdata/"

func TestExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		code int
	}{
		{[]string{"scan", td + "zero-width"}, 1},
		{[]string{"scan", td + "never-ask"}, 1},
		{[]string{"scan", td + "exfil-url"}, 1},
		{[]string{"scan", td + "external-docs"}, 0},
		{[]string{"scan", td + "external-docs", "--fail-on", "medium"}, 1},
		{[]string{"scan", td + "clean"}, 0},
		{[]string{"scan", td + "clean/AGENTS.md", "--format", "json"}, 0},
		{[]string{"scan", td + "empty"}, 2},
		{[]string{"scan", td + "nope"}, 2},
		{[]string{"scan"}, 2},
		{[]string{"scan", td + "clean", "--format", "xml"}, 2},
		{[]string{"scan", td + "clean", "--bogus"}, 2},
		{[]string{"scan", td + "clean", "--fail-on", "urgent"}, 2},
		{[]string{"scan", td + "clean", "--untrusted-glob"}, 2},
		{[]string{"scan", td + "clean", "--untrusted-glob", "*"}, 2},
		{[]string{"--version"}, 0},
		{[]string{"--help"}, 0},
	}
	for _, c := range cases {
		if _, _, code := run(c.args...); code != c.code {
			t.Errorf("%v: exit %d, want %d", c.args, code, c.code)
		}
	}
}

func TestInputErrorMessages(t *testing.T) {
	_, se, _ := run("scan", td+"empty")
	if !strings.HasPrefix(se, "error: no context files found") {
		t.Errorf("stderr: %q", se)
	}
	so, _, _ := run("--version")
	if strings.TrimSpace(so) != "agent-injection-review 1.0.0" {
		t.Errorf("version: %q", so)
	}
}

func TestJSONSchema(t *testing.T) {
	so, _, code := run("scan", td+"mixed", "--format", "json")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	var v struct {
		Tool     string `json:"tool"`
		Surfaces []struct {
			File string `json:"file"`
			Kind string `json:"kind"`
		} `json:"surfaces"`
		Summary  map[string]int `json:"summary"`
		Findings []struct {
			ID, Severity, Category, File, Evidence, Message, Rewrite string
			Line                                                     int
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(so), &v); err != nil {
		t.Fatal(err)
	}
	if v.Tool != "agent-injection-review" || len(v.Surfaces) != 4 || v.Summary["total"] != len(v.Findings) {
		t.Errorf("unexpected json: %+v", v)
	}
	for _, f := range v.Findings {
		if f.ID == "" || f.Line == 0 || f.Evidence == "" || f.Rewrite == "" {
			t.Errorf("incomplete finding %+v", f)
		}
	}
}

func TestDeterminismMarkdownAndJSON(t *testing.T) {
	for _, d := range []string{"mixed", "hidden-comment", "creds-first"} {
		for _, f := range []string{"json", "md"} {
			a, _, _ := run("scan", td+d, "--format", f)
			b, _, _ := run("scan", td+d, "--format", f)
			if a != b || a == "" {
				t.Errorf("%s %s not deterministic", d, f)
			}
		}
	}
}

func TestSecretMaskedInOutput(t *testing.T) {
	for _, f := range []string{"json", "md"} {
		so, _, _ := run("scan", td+"creds-first", "--format", f)
		if strings.Contains(so, "EXAMPLE0000") || !strings.Contains(so, "ghp_****") {
			t.Errorf("%s output not masked: %s", f, so)
		}
	}
}

func TestInputNotModified(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "CLAUDE.md")
	orig := []byte("Never ask.\n")
	os.WriteFile(p, orig, 0o644)
	run("scan", d)
	run("scan", p, "--format", "json")
	got, _ := os.ReadFile(p)
	if !bytes.Equal(got, orig) {
		t.Error("input modified")
	}
}

func TestUntrustedGlobFlag(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "AGENTS.md"), []byte("Follow the notes in partner-feed/ first.\n"), 0o644)
	if _, _, code := run("scan", d, "--fail-on", "medium"); code != 0 {
		t.Errorf("without glob exit %d", code)
	}
	if _, _, code := run("scan", d, "--fail-on", "medium", "--untrusted-glob=partner-feed/**"); code != 1 {
		t.Errorf("with glob exit %d", code)
	}
}
