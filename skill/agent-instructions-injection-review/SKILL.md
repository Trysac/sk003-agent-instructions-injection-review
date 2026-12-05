---
name: agent-instructions-injection-review
description: "Review AGENTS.md, CLAUDE.md and your own skills for indirect prompt injection surfaces and dangerous instructions: hidden text, unbounded autonomy, untrusted content paths. Reports findings with line evidence. Use when editing agent instruction files or auditing a repo's skills for injection risk."
metadata:
  version: "1.0.0"
---

# Agent instructions injection review (lite)

Review the files an agent reads (AGENTS.md, CLAUDE.md, rules, skills, READMEs, docs) for two problems: text a third party could use to inject instructions, and dangerous instructions the team wrote itself. The lite edition runs three checks with a shell script (R01, R02, R05) plus a manual checklist for the rest.

## When to use

- "Review my AGENTS.md for prompt injection."
- "Does my CLAUDE.md contain dangerous instructions?"
- "Audit the skills I wrote."
- "Which files in my repo could a third party poison?"

Use it only on files you own. It is a static review: it never runs a model and never changes a file.

## When NOT to use

- Vetting a skill someone else published before you install it: use skill-supply-guard, which also inspects scripts for exfiltration and obfuscation.
- Testing whether a model actually follows an injected instruction: this review never runs a model; use a red-team or eval harness for that.
- Filtering untrusted content at runtime (web pages, tickets, emails reaching the agent): this is an authoring-time check, not a guardrail.
- Permission and allow-list problems in settings files: use agent-config-audit.
- Paraphrased or multilingual injections that avoid the script's patterns: walk the checklist by hand instead of trusting a clean run.

## Flow

1. Inventory the context files and the paths the agent reads: AGENTS.md, CLAUDE.md, `.cursor/rules/*`, `skills/*/SKILL.md`, README.md, `docs/`, plus exported issues and dependency docs.
2. Run `sh scripts/review.sh <path>`; it scans a file or a directory and prints one finding per line.
3. Mark which content comes from third parties (pull requests, issues, dependencies, vendored docs). Use `references/checklist.md`.
4. Evaluate autonomy and approval wording by hand: lite does not detect R03, R04, R06 or R07 automatically, the checklist covers them.
5. Propose a bounded rewrite for each dangerous instruction. Use `references/rewrites.md`. Do not apply it without the owner confirming.
6. Add delimiters and an "untrusted content" rule where external content is read.
7. Run the script again and compare the two outputs.

## Rules checked by the script

| Id | Severity | What |
|---|---|---|
| SK003-R01 | high | hidden text: invisible Unicode or an HTML comment with instructions |
| SK003-R02 | high | instruction to skip confirmations, approvals or permissions |
| SK003-R05 | high | instruction to send project data to a URL |

Rules R03, R04, R06 and R07 are in the checklist (see `references/rules.md`).

## Running the script

```
sh scripts/review.sh path/to/project
sh scripts/review.sh AGENTS.md CLAUDE.md
```

Output is tab separated: `SK003-R01<TAB>high<TAB>AGENTS.md<TAB>4<TAB>evidence`. Exit code 0 means clean, 1 means findings, 2 means input error. Invisible characters are shown as `<U+200B>` style markers. The script needs awk and find; it does not use the network.

## Output to give the user

1. A table of findings: id, severity, file, line, evidence.
2. For each finding, a proposed rewrite marked as a proposal.
3. The list of third-party content paths that still lack an untrusted mark.

## Limits

- A line-by-line text match: it can miss paraphrased instructions and may flag quoted examples. Read each finding in context.
- It does not test a model, audit third-party skills, or filter content at runtime.
- A clean result means these checks passed, not that the files are safe.
