#!/usr/bin/env python3
"""Fail when a private word appears in what a pull request would publish.

The word list is NOT in this repository. It comes from the repository secret
LLMW_PRIVATE_WORDS (one entry per line) or, for a local check before pushing,
from the file named by LLMW_PRIVATE_WORDS_FILE.

An entry is a case-insensitive substring. An entry that starts with "re:" is a
Python regular expression (e.g. re:\\bfoo\\b). Lines starting with "#" are comments.

Matches are reported by place and entry number only, never by the word itself,
because Actions logs of a public repository are public.

Usage:
  private_words.py diff <base> <head>   added lines, commit messages and branch name of base..head
  private_words.py tree                 every tracked text file
  private_words.py text <name>          stdin (PR title and body)
"""
import os
import re
import subprocess
import sys


def load_entries():
    raw = os.environ.get("LLMW_PRIVATE_WORDS", "")
    path = os.environ.get("LLMW_PRIVATE_WORDS_FILE")
    if path:
        with open(path, encoding="utf-8") as f:
            raw += "\n" + f.read()
    entries = []
    for line in raw.splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("re:"):
            entries.append(re.compile(line[3:], re.IGNORECASE))
        else:
            entries.append(re.compile(re.escape(line), re.IGNORECASE))
    return entries


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True).stdout.decode("utf-8", "replace")


class Checker:
    def __init__(self, entries):
        self.entries = entries
        self.found = 0

    def check(self, where, text):
        for n, e in enumerate(self.entries, 1):
            if e.search(text):
                print(f"{where}: private word #{n}")
                self.found += 1


def check_diff(c, base, head):
    path, line = None, 0
    for l in git("diff", "--unified=0", "--no-color", "--no-ext-diff", f"{base}...{head}").splitlines():
        if l.startswith("+++ "):
            path = l[6:] if l.startswith("+++ b/") else l[4:]
            c.check(f"file name {path}", path)
        elif l.startswith("@@"):
            m = re.search(r"\+(\d+)", l)
            line = int(m.group(1)) if m else 0
        elif l.startswith("+"):
            c.check(f"{path}:{line}", l[1:])
            line += 1
    for sha in git("rev-list", f"{base}..{head}").split():
        c.check(f"commit {sha[:9]} message", git("log", "-1", "--format=%B", sha))
        # A merge made on GitHub (web or API) is committed by GitHub and carries the account's
        # public profile name as author; that name is already on every such commit, so skip it.
        if git("log", "-1", "--format=%ce", sha).strip() == "noreply@github.com":
            continue
        c.check(f"commit {sha[:9]} author", git("log", "-1", "--format=%an %ae", sha))


def check_tree(c):
    for path in git("ls-files", "-z").split("\0"):
        if not path:
            continue
        c.check(f"file name {path}", path)
        try:
            with open(path, encoding="utf-8") as f:
                for i, l in enumerate(f, 1):
                    c.check(f"{path}:{i}", l)
        except (UnicodeDecodeError, IsADirectoryError, FileNotFoundError):
            pass  # binary files are not checked


def main(argv):
    entries = load_entries()
    if not entries:
        print("No private word list: set the LLMW_PRIVATE_WORDS repository secret "
              "(or LLMW_PRIVATE_WORDS_FILE for a local check).")
        return 1
    c = Checker(entries)
    mode = argv[1] if len(argv) > 1 else ""
    if mode == "diff" and len(argv) == 4:
        check_diff(c, argv[2], argv[3])
    elif mode == "tree":
        check_tree(c)
    elif mode == "text" and len(argv) == 3:
        c.check(argv[2], sys.stdin.read())
    else:
        print(__doc__)
        return 2
    if c.found:
        print(f"{c.found} place(s) contain a private word. Replace them with neutral examples.")
        return 1
    print(f"No private words ({len(entries)} entries checked).")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
