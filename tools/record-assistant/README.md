# record-assistant

Records a **real** assistant session (Claude Code, headless) into a transcript the session player
can show. Format: `transcripts/<id>.json` in `.player-spec.md`.

```
python3 tools/record-assistant/record.py <guide-id> <snapshot> --prompt-file <file> --out <id> \
    [--followup <file> ...] [--dry-run]

# example
python3 tools/record-assistant/record.py player-demo-rec start \
    --prompt-file guides/player-demo-rec/prompts/limit.txt --out limit
```

- `<snapshot>` is a folder inside the guide (`guides/<guide-id>/<snapshot>`, e.g. `crawl/start`).
  It is copied to a fresh temp dir; the original is never touched.
- `--prompt-file` is sent verbatim as the first user message. Each `--followup` file is a later
  user message in the **same session** (resumed), so the assistant remembers the earlier turns.
  Keep the prompt files next to the guide (e.g. `guides/<id>/prompts/`) so a re-record is one command.
- `--dry-run` prints the exact `claude` command(s) and costs nothing. Run it first.
- Other flags: `--max-turns` (default 20, per prompt), `--max-budget-usd` (default 1.00, per prompt),
  `--timeout`, `--force` (overwrite an existing id), `--keep-temp`.
- Output: `guides/<guide-id>/transcripts/<id>.json` and `<id>.files/` (the project as the assistant
  left it, so a guide session can build and run exactly what it wrote).

## What runs

`claude -p --model sonnet --output-format stream-json --verbose --tools=Read,Edit,Write
--allowedTools=Read,Edit,Write --disallowedTools=Bash,... --permission-mode acceptEdits --safe-mode
--restricted --setting-sources= --strict-mcp-config --max-turns N --max-budget-usd B`, run with the
temp dir as its working directory and the prompt on stdin.

- Sonnet, file tools only. No shell, no web. `--restricted` also confines the file tools to the
  temp dir. The script aborts if the CLI's own `init` event lists any other tool or any MCP server.
- Keeping the site owner's setup out: `--safe-mode` turns off CLAUDE.md, auto-memory, skills,
  hooks, plugins and MCP; `--setting-sources=` loads no user, project or local settings. The
  recorded `init` shows only built-in skills and no MCP, and a question asking the assistant to
  quote any CLAUDE.md or memory text answered `NONE`. Check again after upgrading Claude Code.
- The `model` field is the id the CLI reports (`claude-sonnet-5-5`), not the alias we asked for.

## What is recorded

User text and assistant text, verbatim. Each successful `Edit` or `Write` becomes a unified diff
(`edits` on the assistant turn, in order). Text from every step of the assistant's turn is joined
with a blank line. The script replays the edits itself and fails if the result differs from the
files on disk, so the diffs cannot disagree with `<id>.files/`. Failed tool calls are not listed
(the run prints a count). Reads are not recorded.

## Redaction check

The temp dir is replaced with `./` everywhere (`/tmp/x/main.go` becomes `./main.go`). Then the
whole transcript **and every result file** is scanned for `/Users/`, `/private/var`, `/var/folders`,
the temp dir, the home directory, the login name, the git user name and email, and any email
address other than `@example.com/.org/.net`. A hit prints the problem, exits with status 2 and
**writes nothing**. Do not patch the output: re-record, or change the prompt.

## Cost

Every recording is real API usage on the site owner's account. The demo cost about $0.03; a longer
multi-turn session on a real guide may cost $0.10 to $1. Keep recordings few: dry-run first,
record one story stage at a time, and use `--max-budget-usd` as a hard stop.

## Honesty rules

- Real recordings only. Never write or edit a transcript by hand.
- Never edit a reply after recording. If it is not usable (wrong, rambling, a different model),
  record again with the same prompt file, or change the prompt and say so in the story.
- A session that hits the turn or budget cap is not recorded.
- The player shows the tool, model and date from the file. Do not change them.
- Recording is not deterministic; re-recording gives a different reply. Commit the one you use.

## Rough edges

- A single-prompt recording saves no session (`--no-session-persistence`). With `--followup`,
  the session must be saved so `--resume` works; it lands in `~/.claude/projects/` under the temp
  dir's name. Delete it with `claude purge <tmpdir>` if you care (the transcript never contains it).
- `--max-turns` works but is not listed in `claude --help` for 2.1.332.
- The assistant has no Glob or directory-listing tool here, so it sometimes says so and guesses
  file names. That is what a file-tools-only session really looks like; keep it.

---

# record_session.py: sessions that run Go, staged, with a full event stream

`record.py` above is unchanged. `record_session.py` is a sibling for sessions where the assistant must be
able to run `go test`, `go vet`, `go run` and `go build`, and where the replay UI needs more than the summary.

```
# stage 1: the first prompt. Keeps the working copy and the Claude session so you can continue.
python3 tools/record-assistant/record_session.py <guide> <snapshot> --out <id> --prompt-file P
# stage 2..n: a human turn written AFTER reading the real output of the stage before
python3 tools/record-assistant/record_session.py <guide> --continue <id> --followup F
# one-shot (nothing kept):          ... --out <id> --prompt-file P --finish
# finish a staged one:              ... --continue <id> --followup F --finish     (or --continue <id> --finish)
# throw a staged one away:          ... <guide> --discard <id>
# see the exact commands first:     ... --dry-run
```

Each stage rewrites `guides/<guide>/transcripts/<id>.json`, `<id>.events.jsonl` and `<id>.files/` with the
whole session so far (stages are appended; nothing earlier changes).

## Running code safely (the important part)

Model-written code never runs on the Mac. There is **no Bash**. The assistant gets Read, Edit, Write and exactly
one MCP server, `golab` (`golab_mcp.py`, python, stdio), whose tools `go_test`, `go_vet`, `go_run`, `go_build`
each run inside a throwaway container of `learngo-runner:dev`:

`--network none` (no network, no DNS), `--memory 1g --cpus 2 --pids-limit 512`, read-only root filesystem,
`--cap-drop ALL`, `no-new-privileges`, non-root user, a timeout inside plus a hard kill from outside, and the
only host path visible is the temp working copy, mounted **read-only** at `/src` and copied to a tmpfs for the run
(so nothing a test or build does can touch the host or the recorded files). Arguments are checked: no shell,
no `-exec`, `-toolexec`, `-o`, `..` or absolute paths. The container gets no environment from the host and the
tool process hands docker only the variables it needs to find its daemon. Nothing reads, passes or sets a credential.

`python3 tools/record-assistant/probe_sandbox.py` proves it with no model: a Go test that tries to write outside
the working dir, read the home directory and a host canary file, and dial out. It passes only if every attempt
fails, then checks the host for stray files.

The recorder checks the CLI's own `init` event and **aborts** unless the tool list is exactly
Read, Edit, Write + the four `mcp__golab__*` tools, the only MCP server is `golab` and it is connected, and
the model id is a Sonnet id without "opus" in it (checked on every stage and on every assistant message).
Claude Code's own sandbox (`--settings`) was not used: the Docker route is stricter (no network at all, no host
files) and does not depend on the host's Go toolchain.

Two details that differ from `record.py`: `--safe-mode` also switches off `--mcp-config`, so it is not used.
Isolation instead comes from `--restricted --setting-sources= --strict-mcp-config --disable-slash-commands`
plus `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1` and `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1` (the recorded `init` shows no
skills and only built-in plugins; a CLAUDE.md placed in a parent folder was not picked up). And the working
copy lives under `~/.cache/learngo-rec/<id>/work` (override with `LEARNGO_REC_WORK`) because Docker Desktop
only shares some host folders (`/var/folders` and `/private/tmp` mount as empty; the recorder checks this).

## Budgets

`--per-turn-budget` (default $1.00, passed to the CLI as `--max-budget-usd`), `--session-budget` (default $3.00,
the total across all stages; the recorder lowers a prompt's cap to what is left, and refuses to start a stage with
nothing left). A stage that hits a turn or budget cap, a timeout, or a rate-limit/auth error is **not recorded**,
the spend is still counted, and the recorder stops without retrying (exit 3 or 4).

## `<id>.events.jsonl`

First line: `{"k":"meta", ...}` with the Claude Code version and model id of every stage (`runs`), the tool list,
the isolation summary and the budget. Then one JSON object per line, in order. `t` = seconds since that stage's
prompt was sent (arrival time of the stream event), `T` = seconds on the active timeline (stages back to back; the
time a human spent deciding is not in it). `t_end`/`T_end` where a block has a duration.

| `k` | fields |
|---|---|
| `user` | `stage`, `text` |
| `think` | a thinking block (content is not kept), `t`..`t_end` |
| `ai` | `text`, `chunks: [[seconds into the block, text], ...]` (the stream's own chunking) |
| `tool` | `id`, `name` (`Read`, `Edit`, `Write`, `go_test`, ...), `input` (arguments) |
| `tool_result` | `id`, `name`, `is_error`, `text` (go output, edit result) or `chars` for Read (contents not kept) |
| `file` | a successful Edit/Write: `file`, `op` (`create`/`edit`), unified `diff`, `after` (the whole file) |
| `term` | a go command: `cmd`, `exit`, `verdict` (`pass`/`fail`/`run`), `dur` (seconds it really took), `out` |
| `turn_end` | `cost_usd`, `num_turns`, `duration_ms`, counts |

Paths are redacted as in `record.py` (the working copy becomes `./`), the container's `/tmp/w` is also shown as
`./`, and the same forbidden-term scan runs over this file; a hit writes nothing and exits 2.
