# Gangway releases

Each version and what it adds. A requirement in `requirements.md` names the version that delivers it. The design is in `blueprint.md`.

Rule for every version: the gate exists before the first command runs. No version ships a way to run something without a yes.

## Versions

| Version | State | What it adds |
|---|---|---|
| 0.1 | Released | The first version: one host, one user, each command approved by hand |
| 0.2 | Released | The install script also installs the controller. The skill is a Claude Code plugin |
| 0.3 | Released | The install says which version it installed, and names `login` only when no auth key is stored. A command cannot attach to the running cli-tool as a debugger, nor write into its memory |
| 0.4 | Released | Decks: a command reaches only the folders the user opens to it. The kernel keeps the wall, with Landlock |

A state is one of three. "Planned": its requirements are written and not all are built. "Built": every requirement of it has its tests, and it is on `main`. "Released": it has a tag and its files are on the releases page.

## 0.1

- **One command, end to end.** The AI asks the controller, the controller asks the cli-tool, the cli-tool asks `y` or `n` and runs the command on yes.
- **The session key.** The cli-tool makes the key and shows the paste line. The controller refuses a call without it. The key is tied to the first AI that uses it.
- **The session length.** 30 minutes to start, another length at start, a question to extend when the time is up, and a maximum that root sets.
- **Tailscale inside both programs.** `login` takes the auth key once. A host with no Tailscale installed reaches the controller by its name. The one-machine mode stays, behind a start option.
- **The time limit of a command.** Past it, the AI is asked to wait or stop, and no answer kills the command. One Ctrl+C at the terminal kills the running command and keeps the session.
- **The log.** Every request and its answer goes to a file on the host.
- **A safe start.** The cli-tool refuses to run as root or with no terminal.
- **The skill.** The AI takes the paste line and calls the controller.
- **The install.** One command puts the cli-tool in the home folder.

Two requirements are in it in part:

- `SES-05`: there is no reconnect yet, so a lost connection ends the session at once and stops the running command.
- `LIM-06`: `COMMAND_TIME_LIMIT`, `QUESTION_WAIT` and `KILL_WAIT` only. `OUTPUT_SIZE_LIMIT` comes with the size cut.

## 0.2

- **The install script installs the controller too.** The word `controller` installs it, and `all` installs both programs. (`INS-08`)
- **The skill is a Claude Code plugin.** One line in Claude Code installs it from this repo. The skill is then `/gangway:board`, and the paste line starts with it, so a line from an older cli-tool does not run it. (`KEY-04`)

## 0.3

- **The install says the version.** The one it was given, or the name of the latest release. (`INS-09`)
- **The install names `login` only when it is needed.** With a stored auth key, the next step it names is the start of the program. (`INS-10`)
- **The cli-tool closes itself to a command.** The kernel refuses a command that attaches to the running cli-tool as a debugger or writes into its memory. (`HOLD-03`)

## 0.4

- **Decks.** The user names the folders a command may reach, each to read or to read and write, with `--deck` or in the settings file. With no deck there is no session. A small base is always open, so that plain tools run. (`DECK-01` to `DECK-11`)
- **A deck added in a live session.** The person at the terminal presses `d` and types it. The AI and the controller cannot add one. (`DECK-12`, `DECK-13`)
- **The AI is told the decks.** (`DECK-14`)
- **A host with no Landlock is not supported.** The cli-tool refuses to start there. (`DECK-15`)

## No version yet

Their requirements are written, and say "No version yet". The order is not decided.

| What | Done when | Requirements |
|---|---|---|
| **Reconnect.** A lost connection does not end the session at once: the cli-tool connects again within a short time. A quiet session stays live | A session lives through a short network drop with the same key, and ends when the drop is too long | `SES-04`, `SES-09` to `SES-12` |
| **Size cut.** Past the size limit, the output is cut with a note and the command runs on | A huge output comes back cut, with a note at the end, and the command still runs to its end | `LIM-05` |
| **Dashboard.** The controller shows live sessions and the log, and can end a session | The page lists a running session and its requests as they happen. The end button kills the session | `CTL-07` to `CTL-09` |
| **Login.** The dashboard asks for a social login. Only accounts on the list in the controller's settings may sign in | An account on the list gets in. Any other account is refused. The dashboard shows nothing without a login | `KEY-06`, `KEY-07`, `CTL-03` to `CTL-05` |
| **Pair a host to a user.** `login` on the host shows a one-time code. The signed-in user types it in the dashboard. The cli-tool shows the account and asks `y`/`n` | After pairing, the host's sessions show under that user only. A used or old code is refused. `n` on the host leaves the host unpaired | `PAIR-01` to `PAIR-11`, `CTL-06` |

## No requirements yet

Always allow: for the exact command, for a program, or for a list of safe read-only commands; for one session or saved.

Known security holes: a command that writes on the cli-tool's terminal, presses a key there, or replaces the cli-tool. `SECURITY.md` lists them.

A fresh Tailscale auth key per session, sudo, approving from the dashboard or another device, dashboard history in SQLite, a second user, showing file changes as a diff.

## Dropped

- **Read a file**, as a second kind of request: `cat` through the gate reads a file.

## Tests

Plain Go tests, no test framework. Each acceptance test of `requirements.md` is a Go test in `acceptance/`.
