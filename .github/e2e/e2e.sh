#!/usr/bin/env bash
# End-to-end run of llmw commands on a copy of the invented bench wiki. Prints FAIL lines; exits 1 on any.
set -u
BIN="$1"; SRC="$2"
T="${RUNNER_TEMP:-/tmp}/e2e wiki dir 한글"; rm -rf "$T"; mkdir -p "$T"
export HOME="$T/home"; mkdir -p "$HOME"; export USERPROFILE="$HOME" XDG_CONFIG_HOME="$HOME/.config" LLMW_LANG=en NO_COLOR=1
W="$T/wiki"; cp -r "$SRC" "$W"
fails=0
run() { local want="$1"; shift; out=$("$BIN" --wiki "$W" --lang en "$@" 2>&1); code=$?; if [ "$code" != "$want" ]; then echo "FAIL (exit $code, want $want): llmw $*"; echo "$out" | head -8 | sed 's/^/    /'; fails=$((fails+1)); fi; }
has() { if ! printf '%s' "$out" | grep -qF -- "$1"; then echo "FAIL: output of last command lacks: $1"; echo "$out" | head -8 | sed 's/^/    /'; fails=$((fails+1)); fi; }
run 0 --version
run 0 where; has "$W"
run 0 check
run 0 index
run 0 save
run 0 -p talk new adr "Read receipts per room" --summary "rooms can turn read receipts off" --body "## Decision
Rooms can turn them off."
run 0 -p talk set ADR-0006 status=confirmed
run 0 -p talk set ADR-0006 related+=ADR-0003 related+=ADR-0004
run 4 -p talk set ADR-0006 summary=changed
run 0 -p talk set ADR-0006 summary="changed #1" --approved "ok"
run 0 -p talk fix ADR-0006 "Rooms can" "Each room can" --note wording
run 0 -p talk history ADR-0006; has "wording"
run 0 -p talk ack ADR-0006 all
run 0 -p talk log ADR-0006
run 0 -p talk note "Only admins turn it off" "admins only"
run 0 -p talk supersede ADR-0006 ADR-0007 --approved "replace it"
run 0 -p talk new q "Do bots count as readers?" --summary "bots and receipts"
run 0 -p talk answer Q-0002 ADR-0007
run 0 -p talk show ADR-0007
run 0 -p talk find room
run 0 -p talk path ADR-0007
run 0 -p talk context
run 0 status
run 0 diff
run 0 save
run 0 -p talk move ADR-0003 --to common --approved "move it"
run 0 save --approved "move it"
run 0 check
printf 'PNG' > "$T/pic one.png"
run 0 -p cal attach SPEC-cal-rooms "$T/pic one.png"
run 0 -p talk dict add room chatroom
run 0 -p talk find chatroom
run 0 save
run 0 dict
run 0 savings
run 0 guide
run 0 guide adr
run 0 skill
run 0 memory
run 0 theme paper --mode dark
run 0 theme --reset
run 0 project add demo "Demo"
mkdir -p "$T/src/docs"; printf '# Intro\nhello\n[more](docs/more.md)\n' > "$T/src/README.md"; printf '# More\nworld\n' > "$T/src/docs/more.md"
run 0 -p demo import "$T/src"
run 0 import --apply
run 0 restore talk:ADR-0001 --approved "restore"
R="$T/repo"; mkdir -p "$R"; cd "$R"; git init -q .
run 0 link demo --agents claude,gpt,gemini,cursor,vscode --mcp
for f in .llmw-link AGENTS.md CLAUDE.md GEMINI.md .claude/settings.json .codex/hooks.json .gemini/settings.json .mcp.json .cursor/mcp.json .vscode/mcp.json; do [ -f "$f" ] || { echo "FAIL: link did not write $f"; fails=$((fails+1)); }; done
run 1 upgrade; has "up to date"
run 0 -p demo context --hook
# MCP: initialize + find + list
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}' '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"llmw_find","arguments":{"query":"room"}}}' > "$T/mcp.in"
out=$("$BIN" mcp --wiki "$W" -p talk < "$T/mcp.in" 2>&1); has '"id":2'
run 0 unlink
cd "$T"
# serve: start, fetch, stop
"$BIN" --wiki "$W" serve --addr 127.0.0.1:8075 > "$T/serve.log" 2>&1 & SP=$!
sleep 3
for u in / /graph /search?q=room /d/talk/ADR-0007 /history; do c=$(curl -s --noproxy '*' -o /dev/null -w '%{http_code}' "http://127.0.0.1:8075$u"); [ "$c" = 200 ] || { echo "FAIL: serve $u -> $c"; fails=$((fails+1)); }; done
kill $SP 2>/dev/null
echo "done: $fails failure(s)"
[ "$fails" = 0 ]
