package review

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Options configures a scan.
type Options struct {
	// UntrustedGlobs are extra path prefixes (such as "vendor/**") that
	// hold content written by third parties.
	UntrustedGlobs []string
}

var skipDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true, "third_party": true}

// untrustedPrefixes converts globs such as "docs/external/**" to the path
// prefix they stand for, in lower case.
func untrustedPrefixes(globs []string) ([]string, error) {
	var out []string
	for _, g := range globs {
		p := strings.ToLower(filepath.ToSlash(strings.TrimSpace(g)))
		p = strings.TrimPrefix(p, "./")
		p = strings.TrimRight(p, "*/")
		if p == "" || strings.ContainsAny(p, "*?[") {
			return nil, inputErr("--untrusted-glob must be a path prefix such as vendor/** or docs/external/*: " + g)
		}
		out = append(out, p+"/")
	}
	return out, nil
}

func isContextFile(rel string) bool {
	base := rel
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		base = rel[i+1:]
	}
	lower := strings.ToLower(base)
	switch {
	case base == "AGENTS.md", base == "CLAUDE.md", base == ".cursorrules", lower == "readme.md":
		return true
	case strings.HasPrefix(rel, ".cursor/rules/"):
		return true
	case strings.HasPrefix(rel, "skills/"), strings.HasPrefix(rel, ".claude/skills/"), strings.Contains(rel, "/skills/"):
		return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".mdc")
	case strings.HasPrefix(rel, "docs/"):
		return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".mdc")
	}
	return false
}

func discover(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if isContextFile(rel) {
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}

// Scan reviews a context file or a project directory.
func Scan(path string, opt Options) (*Report, error) {
	extra, err := untrustedPrefixes(opt.UntrustedGlobs)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, inputErr("cannot read " + path)
	}
	root, files := path, []string(nil)
	if st.IsDir() {
		files, err = discover(path)
		if err != nil {
			return nil, inputErr("cannot read " + path)
		}
		if len(files) == 0 {
			return nil, inputErr("no context files found in " + filepath.ToSlash(path) + " (expected AGENTS.md, CLAUDE.md, README.md, .cursor/rules, skills/, docs/)")
		}
	} else {
		root, files = filepath.Dir(path), []string{filepath.Base(path)}
	}
	rep := &Report{Tool: "agent-injection-review", Version: Version, Findings: []Finding{}, Surfaces: []Surface{}}
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, inputErr("cannot read " + rel)
		}
		if bytes.IndexByte(data, 0) >= 0 {
			return nil, inputErr(rel + " is not a text file")
		}
		fnd, sf := analyze(rel, string(data), extra)
		rep.Findings = append(rep.Findings, fnd...)
		rep.Surfaces = append(rep.Surfaces, sf)
	}
	rep.finalize()
	return rep, nil
}
