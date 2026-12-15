#!/bin/sh
# Run by Claude Code at session start (see .claude/settings.json).
#
# Deploys the shared agents and skills that pollen.yaml pins into .claude/,
# using the pollen release that mise.toml pins and mise.lock checksums.
#
# It never stands in the way of a session. Every way of failing ends in one
# line on stdout, which Claude Code hands to the model, and exit 0. When nothing
# changed it prints nothing.

say() { printf 'shared agents: %s\n' "$1"; }

# One short line saying why a tool failed: its first error line, since mise and
# pollen both put the cause there and follow it with hints, else its last line.
why() {
  line=$(printf '%s\n' "$1" | grep -m 1 -e 'ERROR' -e '^Error')
  [ -n "$line" ] || line=$(printf '%s\n' "$1" | grep -v '^[[:space:]]*$' | tail -n 1)
  printf '%s\n' "$line" | sed 's/^[[:space:]]*//' | cut -c1-200
}

cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null || exit 0
[ -f pollen.yaml ] && [ -f mise.toml ] || exit 0

# A session started from the desktop app or an IDE does not always have the
# PATH a terminal has, so look where mise installs itself as well.
mise=$(command -v mise 2>/dev/null)
if [ -z "$mise" ]; then
  for candidate in "$HOME/.local/bin/mise" /opt/homebrew/bin/mise /usr/local/bin/mise; do
    if [ -x "$candidate" ]; then
      mise=$candidate
      break
    fi
  done
fi
if [ -z "$mise" ]; then
  say "not deployed, mise is not installed (https://mise.jdx.dev)"
  exit 0
fi

# mise checks a download against mise.lock whenever the lock has an entry for
# it. MISE_LOCKED=1 also makes it refuse a version or a platform the lock has no
# entry for, instead of installing it unchecked. The binary is then asked for by
# its tool name, so that no other `pollen` in the toolset can answer.
if ! out=$(MISE_LOCKED=1 "$mise" install 'github:groupbees/pollen' 2>&1); then
  say "not deployed, mise could not install pollen: $(why "$out")"
  exit 0
fi
pollen=$("$mise" which --tool 'github:groupbees/pollen' pollen 2>/dev/null)
if [ ! -x "$pollen" ]; then
  say "not deployed, mise installed pollen but cannot say where"
  exit 0
fi

# The repository pollen.yaml names is public, so if git or ssh ever asks for a
# password or a host key something is wrong, and it must fail, not wait: no
# terminal prompt, no ssh prompt (a gitconfig may rewrite https to ssh), no stdin.
if ! out=$(GIT_TERMINAL_PROMPT=0 GIT_SSH_COMMAND='ssh -o BatchMode=yes' \
    "$pollen" update </dev/null 2>&1); then
  say "not refreshed, pollen update failed: $(why "$out")"
  exit 0
fi

# pollen ends with one summary line per directory, such as
# "7 agents in .claude/agents: 7 unchanged". Only a change is worth a line.
printf '%s\n' "$out" | grep ' in \.claude/' | grep -v -E ': [0-9]+ unchanged$' |
  while IFS= read -r line; do say "$line"; done
exit 0
