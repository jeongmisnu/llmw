# Search bench data

An invented wiki for comparing `llmw find` ranking and the search dictionary. Nothing here comes from a real project.

- `wiki/`: a made-up company with three internal tools that call each other, plus a common scope
  - `talk`: team messenger (rooms, mentions, bots, slash commands, cards from other tools)
  - `cal`: schedule tool (events, rooms, free/busy, away events, sharing to a chat room)
  - `sign`: approval tool (approval lines, leave requests, approval cards in the messenger)
  - the tools name the same thing differently (the messenger's "일정 카드" is the schedule tool's "일정 스냅샷" and the common docs' "임베드"), so each scope has a dictionary in `.llmw/dict.json`
  - superseded and proposed decisions next to confirmed ones, sections marked "(대체됨)", long tables and daily logs as noise
- `queries.tsv`: questions with the expected line, by kind: `easy` (words as written), `syn` (other words, needs the dictionary), `cross` (another tool's name for it), `status` (a superseded doc also matches), `head` (a word only in the section heading), `talk` (asked like a sentence), `none` (no answer in the wiki, gold `-`: anything shown counts as handed wrongly)

Run the comparison table:

    LLMW_BENCH=1 go test ./internal/app -run TestSearchBench -v

Ranking modes are tried with `LLMW_FIND_RANK` (comma list of `mix`, `heading`, `near`, `title`, `state`; the default is `mix,heading`, and `plain` is the old way: only lines with every word); the dictionary is turned off with `LLMW_DICT_OFF=1`.

The same run prints the input hook table (`llmw prompt`, wiki SPEC-prompt-hook): how often it handed the expected document, stayed quiet, or handed documents for a message with no answer.
