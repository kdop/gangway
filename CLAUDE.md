# CLAUDE.md — Gangway project instructions

Voice: `.claude/rules/voice.md`. Rules: `.claude/rules/`.
Git work: the `git` skill.

Talk to the user in laconic caveman English.

Continuity between sessions comes from the docs. If it is not in the docs or the code, it
is gone next session. There is no diary.

## Project context

Gangway is temporary remote access for AI, with just-in-time approval of commands. `docs/blueprint.md`
says what it is. `docs/decisions.md` says how it is built and why. Read it before any work on
the design or on security.

### Files

| File | Purpose |
|---|---|
| `README.md` | The front page: what Gangway is, what it looks like, how it works, the short way to install and start it, and the known limits |
| `DEVELOPMENT.md` | For work on the code: the folders, the one-machine trial, the build, how to make a release, the tests, and the list of design files |
| `SECURITY.md` | What keeps it safe, known holes, and how to report a hole |
| `LICENSE` | The MIT license |
| `install.sh` | Puts the cli-tool, the controller or both into `~/.local/bin` |
| `build.sh` | Builds both programs into `build/` |
| `.claude-plugin/marketplace.json` | The list file that offers the skill to Claude Code as the plugin `gangway` |
| `site/index.html` | The web page that shows Gangway off. GitHub Pages serves it |
| `docs/blueprint.md` | The design: parts, session flow, gate, key, security, open questions |
| `docs/decisions.md` | The decisions, each with its reason |
| `docs/releases.md` | The versions: what each adds, its state, and what has no version yet |
| `docs/requirements.md` | The hard requirements, each with its acceptance tests. The IDs are carried by the Go tests |
| `docs/architecture.md` | How the parts are built to meet the requirements: the API, the messages, the pieces |
| `docs/api.md` | How a person calls the API by hand with `curl`: each call, each answer, each error |
| `docs/install.md` | For a person who installs and runs it: the detail the README leaves out. Decks, the session, a controller on another machine, a set version, the build, update, uninstall |
| `docs/design.md` | The inside of each piece that has states, with its unit tests. A piece is added just before it is built |
| `docs/diagrams.md` | The design as Mermaid diagrams: parts, session, gate, failures, trust, pairing |
| `docs/ux.md` | How the tool looks and feels: prompts, messages, small touches |
| `.claude/` | Rules (`rules/`, with the voice in `rules/voice.md`) and skills (`skills/`). Not in git: it lives on the work machine only |

### Where a thing is written

A decision and its reason go into `docs/decisions.md`. The rest of the design goes into `docs/`. When a thing
was done is in git. Nothing is written as a timeline.

## Operational rules

1. **Write a decision down when it settles** — in the doc it belongs to, under the rules in `.claude/rules/notes.md`
2. **Push back only on a bad decision** — name the fact or the risk behind it. With none, do what he asks. No opinion for its own sake
3. **Push back on architecture** — when something is wrong, say so and say why
4. **Search before asking** — `grep -rn` the docs and the code first
5. **Cite the source before concluding** — on any security or architecture call, read the code or the doc and cite the line. Summaries are not sources
6. **Security is the product risk** — this tool is remote execution by design. Any change that widens what a session can do needs the owner's go
