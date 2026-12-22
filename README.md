# Gangway

![Test coverage of cli, controller and shared](https://kdop.github.io/gangway/coverage.svg)

Temporary remote access for AI, with just-in-time approval of commands.

An AI tool like Claude Code asks to run a command on a remote machine. Someone at that machine sees the exact command and presses `y` or `n`. Nothing runs without a yes.

```
  ── request 1 ──────────────────────────  29 min left

  > grep ERROR app.log | tail -n 20

  run it?   y yes   n no 

  │ 14:02:11 ERROR disk full
  │ 14:02:15 ERROR disk full

  ✓ ended, exit 0, 2 lines sent to the AI
```

> [!WARNING]
> Experimental, with known security holes. Do not use it on a machine you care about.

Commands are sandboxed to the folders you allow. Sessions expire after 30 minutes. The host opens no ports: it connects out over Tailscale. Each program is a single binary that needs no root. Linux only, kernel 6.2 or newer.

## Setup

To install the skill to Claude Code:

```
/plugin install gangway --marketplace kdop/gangway
```

## Network

### Run controller and CLI on the same machine

No Tailscale needed.

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- all

gangway-controller --local           # terminal 1
gangway --local --deck /var/log:r    # terminal 2
```

The session prints a line like `/gangway:board http://127.0.0.1:8642 gw_4f9c…`. Paste it into Claude Code.

### Run controller and CLI on the same network

TODO: not supported yet.

### Run over a Tailscale network

Particularly useful to connect VMs, remote hosts and the like. Create two auth keys in the Tailscale admin console. Controller key: reusable, not ephemeral. Host key: reusable, ephemeral, tagged so your ACLs let it reach only the controller.

On the controller machine:

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- controller
gangway-controller login
gangway-controller
```

On each host:

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh
gangway login
gangway --deck /var/log:r --deck ~/app:rw
```

The controller API listens on `127.0.0.1:8642` only. Run the controller where the AI tool runs, or reach it through an SSH tunnel or a reverse proxy with `--public-address https://controller.example`.

To update, run the install command again. Specific version: `sh install.sh v0.1.0`. From source: `./build.sh`.

## Limit folder access with decks

A deck is a folder that commands may access: `:r` to read and execute, `:rw` to also write. Every session needs at least one. Everything else is blocked, including your home folder, `/etc` and `/tmp`.

Press `d` during a session to add a deck. The AI cannot request one. Save default decks as `DECK = /var/log:r` lines in `~/.config/gangway/settings`.

## Known limitations

One bad approval can compromise later ones: a command may cover a real prompt with fake text, press a key for you, or replace the `gangway` binary. The sandbox blocks the direct ways, but a command can still ask a program running outside it, such as `docker` or `systemctl`, to do the work. Everything inside a deck is exposed, and the network is not restricted. There is no rate limiting. See [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE). Provided "as is", without warranty of any kind.
