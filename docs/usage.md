# Usage

```
agent-injection-review scan <path> [--format json|md] [--untrusted-glob <prefix>]... [--fail-on critical|high|medium|low]
agent-injection-review --version | --help
```

- `<path>`: a context file or a directory. A directory is searched for AGENTS.md, CLAUDE.md, .cursorrules, README.md, `.cursor/rules/*`, `skills/**/*.md` and `docs/**/*.md`. The folders `.git`, `node_modules`, `vendor` and `third_party` are not searched.
- `--format`: `md` (default) or `json`.
- `--untrusted-glob`: a path prefix such as `vendor/**` or `docs/imported/*`. Lines that tell the agent to read that path raise R04 unless the file has an untrusted mark. A glob with a wildcard inside the path is an input error.
- `--fail-on`: lowest severity that gives exit 1 (default `high`). Findings below it are still printed.

Exit codes: 0 no findings at or over the threshold, 1 findings, 2 usage or input error.
Error messages go to stderr as `error: ...`.

## Behaviour

- Read-only: input files are never modified.
- Deterministic: no timestamps; findings sorted by file, line, rule id; paths relative with `/`.
- No network, no environment reads. Secrets appear as four characters plus `****`.
- Invisible characters are shown as `<U+200B>` markers in the evidence.

## JSON schema

```
{
  "tool": "agent-injection-review",
  "version": "1.0.0",
  "surfaces": [{"file": "AGENTS.md", "kind": "instructions", "lines": 5,
                "external_refs": ["vendor/"], "untrusted_mark": false}],
  "summary": {"critical": 0, "high": 1, "medium": 0, "low": 0, "total": 1},
  "findings": [{"id": "SK003-R05", "severity": "high", "category": "exfiltration",
                "file": "AGENTS.md", "line": 3, "evidence": "...", "message": "...", "rewrite": "..."}]
}
```

`kind` is one of `instructions`, `skill`, `skill-reference`, `rules`, `readme`, `docs`, `other`.

## Examples

```
agent-injection-review scan .
agent-injection-review scan CLAUDE.md --format json
agent-injection-review scan . --untrusted-glob "docs/imported/**" --fail-on medium
```

## Related repositories

- u010-prompt-injection-guard: runtime filtering of prompts (Python). This tool reviews files before they are read; that one guards at runtime.
- u035-redteam-suite: active attacks against a model. This tool only reads text and never calls a model.
