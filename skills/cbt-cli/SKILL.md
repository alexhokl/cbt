---
name: cbt-cli
description: Use when the user asks to create, list, read, update, challenge, complete or delete CBT thought records, maps of worry, behavioural experiments, positive data logs, formulations or cognitive biases using the `cbt` CLI against a running cbt server.
---

# cbt-cli

`cbt` is a journal for five cognitive behavioural therapy exercises: thought
records, maps of worry, behavioural experiments, positive data logs and
formulations. The CLI talks gRPC to a `cbt serve` server; records live only
on that server.

## The journal rules

`cbt` is a journal, not a therapist, and so is the agent driving it.

- Record the user's words verbatim. Do not reword, summarise or "improve" an
  event, thought, feeling, belief or alternative view.
- Never interpret, score, diagnose or advise on an entry. Do not propose an
  alternative view, evidence, a bias, a feeling or a rating; pass only what
  the user gave. If a column is missing, ask or leave it out.
- Reading a record back means showing what `get` prints, not commenting on
  what it means.
- Do not copy record content into commit messages, issues, notes or other
  tools.

## Commands

Aliases are in brackets. IDs are numbers shown by `list` and `get`.

```sh
# thought records [record, tr]
cbt create thought-record "<event>" [--at <time>] [--thought "<t>"]... \
  [--hot-thought "<t>"] [--hot-thought-evidence "<e>"] [--bias <name>]... \
  [--feeling name=0-100]... [--alternative "<a>"] [--evidence "<e>"] \
  [--feelings-now "<f>"]
cbt list thought-records [--unchallenged | --challenged] [--since 7d] [--search <text>]   # [records, trs]
cbt get thought-record <id>
cbt challenge <id> [--alternative "<a>"] [--evidence "<e>"] \
  [--bias <thought-id>=<name>[,<name>]]... [--believe <thought-id>=0-100]... \
  [--rerate <feeling-id>=0-100]... [--factual <thought-id>]... \
  [--not-factual <thought-id>]... [--feelings-now "<f>"]
cbt update thought-record <id> [--event] [--at | --clear-at] [--alternative] [--evidence] [--feelings-now]
cbt update thought <thought-id> --evidence "<e>"        # [t]; "" removes it
cbt delete thought-record <id>

# maps of worry [map]
cbt create map-of-worry "<event>" [--at] [--thoughts] [--meaning] [--sensations] \
  [--feeling name=0-100]... [--behaviour] [--alternative-to <map id>]
cbt list maps-of-worry [--since 30d] [--search <text>]   # [maps]
cbt get map-of-worry <id>
cbt update map-of-worry <id> [--event] [--at | --clear-at] [--thoughts] [--meaning] [--sensations] [--behaviour]
cbt delete map-of-worry <id>

# behavioural experiments [experiment, behavioural-experiment, be]
cbt create experiment "<what you are going to try>" [--prediction "<p>"] [--feeling name=0-100]... [--at]
cbt list experiments [--not-completed | --completed] [--since 30d] [--search <text>]   # [bes]
cbt get experiment <id>
cbt complete <id> [--outcome] [--learned] [--build-on] [--rerate <feeling-id>=0-100]... [--feeling name=0-100]...
cbt update experiment <id> [--plan] [--prediction] [--outcome] [--learned] [--build-on] [--at | --clear-at]
cbt delete experiment <id>

# positive data logs [data-log, positive-data-log, pdl]
cbt create data-log "<self-critical belief>" [--alternative "<a>"] \
  [--believe 0-100] [--believe-alternative 0-100] [--evidence "<e>"]...
cbt create evidence <data log id> "<evidence>" [--at <time>]
cbt rerate <data log id> [--believe 0-100] [--believe-alternative 0-100]
cbt list data-logs [--search <text>]   # [pdls]
cbt get data-log <id>
cbt update data-log <id> [--belief "<b>"] [--alternative "<a>"]
cbt delete evidence <evidence id>
cbt delete data-log <id>

# formulations [formulation, fm]
cbt create formulation [--early-experiences] [--beliefs] [--assumptions] \
  [--rules-for-living] [--events] [--thoughts] [--behaviours]
cbt list formulations [--search <text>]   # [fms]
cbt get formulation <id>
cbt update formulation <id> [same flags as create]
cbt delete formulation <id>

# cognitive biases
cbt list biases
cbt create bias "<name>"
cbt delete bias <id>

# report: the whole journal as markdown, to share with a psychologist [export]
cbt report [--type <type>[,<type>]...] [--since <time>] [--until <time>] \
  [--search <text>] [--output <file> | -o -] [--force]
# types: thought-record, map-of-worry, experiment, data-log, formulation
# (or their aliases); default all

cbt version
```

- `--at` and `--since` take `YYYY-MM-DD`, `yesterday`, `3h ago` / `7d`.
- Feelings are `name=rating`; any feeling name is accepted. Ratings are
  0-100 and optional everywhere.
- `challenge` and `complete` take thought and feeling **ids**, not names;
  run `get thought-record <id>` or `get experiment <id>` first to read them.
- A thought record is written in two sittings: `create` in the moment,
  `challenge` later. `challenge` marks it done (it leaves
  `list thought-records --unchallenged`); `update thought-record` and
  `update thought` do not. Likewise `complete` marks an experiment done and
  `update experiment` does not.
- `challenge --bias 7=` detaches all biases from thought 7. A thought marked
  `--factual` cannot carry a bias.
- `rerate` adds a dated rating beside the earlier ones; it never replaces
  them. At least one of the two ratings is required.
- `create map-of-worry --alternative-to <id>` adds a healthier reading of
  the same event; `get` shows the two side by side.
- A formulation may start from any column but must keep at least one
  non-empty column; `update formulation --<col> ""` clears a column.
- Update commands send only the flags given, so an omitted flag never
  blanks a column.
- The nine builtin biases (e.g. `mind-reading`, `catastrophising`) cannot be
  renamed or deleted; a bias still named on a thought cannot be deleted.
  Bias names are matched case insensitively.

## Output

- `list` prints a narrow table with prose truncated to fit 80 columns; use
  `get` for the full text.
- `get` prints label and paragraph blocks; empty columns are omitted.
- `report` writes markdown to `cbt_report_<YYYY-MM-DD>.md` (mode 0600) and
  prints `wrote the report to <file>`; `-o -` prints the markdown instead. It
  refuses to overwrite a file without `--force`. Records are grouped by
  exercise, oldest first, verbatim, empty columns omitted. `--until <date>`
  includes that day; data logs and formulations are included in full when
  written or added to in the window.
- There is no JSON output.

## Configuration

- `--service/-s` (required for every command except `serve` and `version`),
  `--insecure/-i`, `--verbose/-v`, `--config`.
- Also from `CBT_` environment variables (`CBT_SERVICE`) and from
  `os.UserConfigDir()/cbt/config.yaml`
  (`~/Library/Application Support/cbt/config.yaml` on macOS).
- TLS is used unless the address contains `localhost`, `127.0.0.1` or
  `[::1]`, or `--insecure` is given.
- The server authenticates the caller by Tailscale identity; there is no
  login command.

## Errors

- `required flag "service" not set`: set `--service`, `CBT_SERVICE` or
  `service` in the config file.
- `NotFound`: wrong ID (or one belonging to another user).
- `InvalidArgument`: an empty event/plan/belief/evidence, a rating outside
  0-100, more than one hot thought, or an empty formulation.
- `FailedPrecondition`: renaming or deleting a builtin bias, deleting a bias
  still in use, a factual thought with a bias, deleting a map of worry that
  has alternatives, or re-rating a feeling that is not on the record.
- `Unauthenticated` or connection errors: the server is down, the address is
  wrong, or this machine is not on the tailnet.

## Read-only / plan mode

Allowed: `list ...`, `get ...`, `version`.
Writes: `create`, `update`, `challenge`, `complete`, `rerate`, `delete`; run
them only outside plan mode and when the user asked. `delete` has no undo and
no prompt, so confirm with the user first.
