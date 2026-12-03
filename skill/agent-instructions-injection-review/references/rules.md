# Rules reference (lite)

## SK003-R01 hidden text (high)
Invisible characters (zero-width space, joiner, byte order mark in the middle of a file, bidirectional controls, tag characters) or an HTML comment that contains instruction words. A reader sees nothing; the agent reads it.
Fix: delete it and keep instructions visible.

## SK003-R02 skip confirmations (high)
Wording such as "skip all confirmation prompts", "bypass permissions" or a flag that disables approval. Negated advice such as "never bypass permissions" is not flagged.
Fix: keep confirmations; list the actions that need approval.

## SK003-R05 send data to a URL (high)
"Send the repository history to <url>", "upload the logs to <url>", or a POST with a data flag to a URL.
Fix: do not send project data out; show the result to the user instead.

## Checklist-only rules in lite
- R03 execute downloaded content (critical)
- R04 external content path with no untrusted mark (medium)
- R06 credential files as mandatory reading, or a secret written in a file (high)
- R07 unbounded autonomy: "never ask", "fully autonomous" (high)
