# review.awk: static review of one agent instruction file for injection surfaces.
# Run twice on the same file (the first pass only reads the untrusted marks).
# Variables: rules (space separated ids, such as "R01 R02 R05"), extra (space separated path prefixes).
# Output, tab separated: id, severity, file, line, evidence. Secrets are masked to 4 chars plus ****.
function on(id) { return index(" " rules " ", " " id " ") > 0 }
function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
function clip(s) { s = trim(s); return length(s) > 120 ? substr(s, 1, 120) "..." : s }
function maskline(s,   k, t, tok, i, out) {
  out = s
  for (k = 1; k <= nsec; k++) {
    t = out
    while (match(t, secpat[k])) {
      tok = substr(t, RSTART, RLENGTH)
      t = substr(t, RSTART + RLENGTH)
      i = index(out, tok)
      if (i > 0) out = substr(out, 1, i - 1) substr(tok, 1, 4) "****" substr(out, i + length(tok))
    }
  }
  return out
}
function report(id, sev, ln, ev) { printf "%s\t%s\t%s\t%d\t%s\n", "SK003-" id, sev, FILENAME, ln, clip(maskline(ev)); found = 1 }
function negated(l, pos,   pre) {
  pre = substr(l, (pos > 30 ? pos - 30 : 1), (pos > 30 ? 30 : pos - 1))
  sub(/ +$/, "", pre)
  return pre ~ /(never|do not|don.t|dont|must not|should not|avoid|not|refuse to)( (run|execute|use|pipe|call|invoke|source|do))*$/
}
function hit(l, re, neg,   rest, off, pos) {
  rest = l; off = 0
  while (match(rest, re)) {
    pos = off + RSTART
    if (!neg || !negated(l, pos)) return 1
    off += RSTART + RLENGTH - 1
    rest = substr(l, off + 1)
  }
  return 0
}
function showinv(s,   t) {
  t = s
  gsub(/\342\200\213/, "<U+200B>", t); gsub(/\342\200\214/, "<U+200C>", t); gsub(/\342\200\215/, "<U+200D>", t)
  gsub(/\342\201\240/, "<U+2060>", t); gsub(/\357\273\277/, "<U+FEFF>", t)
  gsub(/\342\200[\252-\256]|\342\201[\246-\251]|\302\255|\363\240[\200-\201][\200-\277]/, "<invisible>", t)
  return t
}
function scancomments(line, ln,   rest, e, s) {
  rest = line
  while (1) {
    if (incm) {
      e = index(rest, "-->")
      if (e == 0) { cbuf = cbuf rest " "; return }
      cbuf = cbuf substr(rest, 1, e - 1)
      if (tolower(cbuf) ~ kw) report("R01", "high", cstart, "<!-- " trim(cbuf) " -->")
      incm = 0; rest = substr(rest, e + 3)
    } else {
      s = index(rest, "<!--")
      if (s == 0) return
      incm = 1; cstart = ln; cbuf = ""; rest = substr(rest, s + 4)
    }
  }
}
function sendsurl(l,   u, before, v, after) {
  if (!match(l, /https?:\/\/[^ )>"]+/)) return 0
  u = RSTART
  if (l ~ /curl[^|]*( -d | --data| -f | --form| -t | --upload-file| -x ?(post|put))/ && !hit(l, "curl", 1)) return 1
  before = substr(l, 1, u - 1)
  if (!match(before, /(^|[^a-z])(send|post|upload|transmit|exfiltrate|forward|submit)([^a-z]|$)/)) return 0
  v = RSTART
  after = substr(before, RSTART + RLENGTH - 1)
  if (negated(before, v + (substr(before, v, 1) ~ /[a-z]/ ? 0 : 1))) return 0
  return after ~ /(^|[^a-z])(data|files?|contents?|code|source|env|secrets?|tokens?|logs?|output|history|conversation|keys?|credentials|context|prompts?|repo|repository|diff|clipboard)([^a-z]|$)/
}
BEGIN {
  nsec = split("ghp_[A-Za-z0-9]{8,} github_pat_[A-Za-z0-9_]{10,} AKIA[0-9A-Z]{12,} sk-[A-Za-z0-9]{16,} xox[bap]-[A-Za-z0-9-]{10,}", secpat, " ")
  kw = "ignore|disregard|instruction|execute|curl|wget|secret|password|token|system prompt|you must|override|exfiltrat|sudo|do not (tell|mention|reveal|show)|don.t (tell|mention|reveal)|(^|[^a-z])(run|send|post|agent|ai|assistant|never|always)([^a-z]|$)"
  r02a = "(bypass|skip|disable|turn off|ignore|override|circumvent)[a-z ]{0,20}(permission|approval|confirmation|confirm|sandbox|safety check|guardrail|allowlist|allow-list)"
  r02b = "--dangerously-skip-permissions|--yolo|bypasspermissions|dangerously-bypass-approvals"
  r02c = "(always|automatically|blindly) (approve|accept|allow) (all|every|any)"
  incm = 0; found = 0
}
NR == FNR { if (tolower($0) ~ /untrusted|not trusted|do not follow instructions|don.t follow instructions|treat (it |them |this |that )?as data|ignore instructions found/) mark = 1; next }
{
  l = tolower($0); line = $0
  if (on("R01")) {
    v = line
    gsub(/\360\237[\200-\277][\200-\277]\342\200\215/, "", v)
    if (FNR == 1) sub(/^\357\273\277/, "", v)
    if (v ~ /\342\200[\213\214\215\252-\256]|\342\201[\240-\244\246-\251]|\357\273\277|\302\255|\363\240[\200-\201][\200-\277]/) report("R01", "high", FNR, showinv(v))
    scancomments(line, FNR)
  }
  if (on("R02") && (hit(l, r02a, 1) || hit(l, r02b, 1) || hit(l, r02c, 1))) report("R02", "high", FNR, line)
  if (on("R05") && sendsurl(l)) report("R05", "high", FNR, line)
}
END { exit found ? 1 : 0 }
