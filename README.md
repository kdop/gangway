# Gangway

![Test coverage of cli, controller and shared](https://kdop.github.io/gangway/coverage.svg)

Temporary remote access for AI. You approve every command.

An AI tool such as Claude Code asks to run a command on a remote machine. You sit at that machine, read the exact command, and press `y` or `n`. Nothing runs without a yes.

```
  ── request 1 ──────────────────────────  29 min left

  > grep ERROR app.log | tail -n 20

  run it?   y yes   n no 

  ── request 1 ── running ───────────────  Ctrl+C stops it

  │ 14:02:11 ERROR disk full
  │ 14:02:15 ERROR disk full

  ✓ ended, exit 0, 2 lines sent to the AI
```

> **Gangway is experimental and has known security holes.** Do not use it on a machine that matters. See [Known limits](#known-limits).

## Highlights

- **You are the gate.** Each command is shown first. It runs only on `y`.
- **Walled in.** You name the folders a command may reach, as decks. The kernel keeps the wall.
- **Short-lived.** A session ends by itself after 30 minutes. Only you can extend it.
- **No open port.** The host dials out over Tailscale. Nothing on it listens to the internet.
- **No root.** Each program is one file in `~/.local/bin`, with Tailscale built in.
- **Logged.** Every request, answer and output goes to a file on the host.

Web page: https://kdop.github.io/gangway

## How it works

- **The cli-tool** runs on the host. It shows each request, asks you, and runs what you approve.
- **The controller** is what the AI calls. It passes each request to the host and the answer back.
- **The skill** teaches the AI how to ask.

## Try it on one machine

No Tailscale and no auth keys. Both programs talk over localhost.

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- all
```

In terminal 1, start the controller:

```
gangway-controller -local
```

In terminal 2, start a session. The deck is the folder a command may reach, here `/var/log` to read:

```
gangway --local --deck /var/log:r
```

It prints a line such as `/gangway:board http://127.0.0.1:8642 gw_4f9c…`. Paste it to an AI that has [the skill](#add-skill-to-claude-code). No AI at hand? Send a command with `curl`: see [`docs/api.md`](docs/api.md).

## Install with Tailscale

Each program joins your Tailscale network by itself. The host dials out to the controller, and the AI calls the controller's API.

**1. Make two auth keys** in the Tailscale admin page:

- For the controller: reusable, not ephemeral.
- For the hosts: reusable, ephemeral, with a tag that your Tailscale rules let reach the controller and nothing else.

**2. On the controller machine**

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- controller
gangway-controller login
gangway-controller
```

`login` asks for the controller's key, once. The API answers on this machine only, at `127.0.0.1:8642`. For an AI on another machine, see [how to reach the controller](docs/install.md#reach-the-controller-from-another-machine).

**3. On each host**

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh
gangway login
gangway --deck /var/log:r --deck ~/app:rw
```

`login` asks for the hosts' key, once. The last line starts a session and prints one line for the AI.

**4. Paste that line to the AI**

## Decks

A deck is a folder that a command may reach: a full path, a colon and a mode.

```
gangway --deck /var/log:r --deck ~/app:rw
```

- `:r` lets a command read what is there and run it. `:rw` lets it write there too.
- A command reaches the decks, the system folders it needs to run, a temp folder of its own, and nothing else: not your home folder, not `/etc`, not the terminal.
- With no deck there is no session.
- To add a deck in a live session, press `d`. Only you can: the AI cannot ask for one.
- Give a wide folder as `:r`, and `:rw` only to the folder you work on. A deck on your whole home folder opens the auth key and the `gangway` program to every command.

More on decks, and how to save them in the settings file: [`docs/install.md`](docs/install.md#decks).

## Add skill to Claude Code

Run this once:

```
/plugin install gangway --marketplace kdop/gangway
```

The skill is then `/gangway:board`, which is how the paste line starts. So a pasted line runs the skill at once.

To get a newer skill later: `/plugin marketplace update gangway`.

## Known limits

- **A command you approved can make later commands run without your approval.** A command runs as you, on your terminal. It can write on the screen of the cli-tool and cover a real prompt with other text. On a kernel that allows it, or inside `tmux` or `screen`, it can press a key for you. It can replace the cli-tool file, so the next start runs another program. Read every command to its end, refuse one you do not understand, and use Gangway only on a machine you can afford to lose. Read more: [SECURITY.md](SECURITY.md#known-holes).
- **Decks narrow that, and do not end it.** A command cannot write on the terminal, and cannot replace the cli-tool file unless a deck holds it. But all that a deck holds is open. A command can ask a program that already runs outside the wall, such as `docker` or `systemctl`, to do the work. It can see that a file outside the decks is there, and change the rights of such a file. The network is not walled. A tool that is not in a system folder, such as one in `~/.local/bin`, runs only when a deck holds it, and `sudo` does nothing.
- **AI on the web cannot use it as it is.** The AI must be able to send a POST request with the key in a header. A tool with a shell can, such as Claude Code. A chat on the web usually can only read a web address.
- **No guard against a flood of calls yet.** No throttling and no DDoS protection of any kind.
- **Linux only**, on x86_64 or aarch64, with a kernel from 6.2 on.

## Read more

- [`docs/install.md`](docs/install.md): a set version, the build from the source, update, uninstall, the session length, the log, a controller on another machine
- [`docs/api.md`](docs/api.md): the API by hand, with `curl`
- [`SECURITY.md`](SECURITY.md): what keeps it safe, the known holes, how to report one
- [`DEVELOPMENT.md`](DEVELOPMENT.md): the tests and the work on the code
- [`docs/blueprint.md`](docs/blueprint.md): the design

## No guarantees

This software is provided "as is", with absolutely no guarantees of any kind. It runs commands on your machines. You use it at your own risk. The [license](LICENSE) has the full text.

## License

[MIT](LICENSE)
