# Gangway

![Test coverage of cli, controller and shared](https://kdop.github.io/gangway/coverage.svg)

Temporary remote access for AI, with just-in-time approval of commands.

Web page: https://kdop.github.io/gangway

An AI tool such as Claude Code asks to run a command on a remote machine. A person at that machine sees the exact command and presses `y` or `n`. Nothing runs without a yes.

**Gangway is experimental and has known security holes.** A command you approved can make later commands run without your approval. Do not use it on a machine that matters. See [Known limits](#known-limits).

To run the tests yourself, or to work on the code, see [DEVELOPMENT.md](DEVELOPMENT.md).

<!-- demo recording goes here -->

## What it looks like

On the remote machine, the host, you start a session and paste one line to the AI:

```
$ gangway --deck /var/log:r --deck ~/app:rw
   ____
  / ___| __ _ _ __   __ ___      ____ _ _   _
 | |  _ / _` | '_ \ / _` \ \ /\ / / _` | | | |
 | |_| | (_| | | | | (_| |\ V  V / (_| | |_| |
  \____|\__,_|_| |_|\__, | \_/\_/ \__,_|\__, |
                    |___/               |___/

  Joining Tailscale ...

  host      build-box
  session   30 min, then you are asked to extend
  network   connected over Tailscale
  log       /tmp/gangway-220257878/session.txt
  decks     /var/log:r
            /home/kks/app:rw
            a command reaches these and nothing else

  Paste this line to the AI:

/gangway:board https://controller.example gw_4f9c…
```

From then on, each command the AI wants is shown to you first:

```
  ── request 1 ──────────────────────────  29 min left

  > grep ERROR app.log | tail -n 20

  run it?   y yes   n no 
```

Press `y`, and it runs:

```
  ── request 1 ── running ───────────────  Ctrl+C stops it

  │ 14:02:11 ERROR disk full
  │ 14:02:15 ERROR disk full

  ✓ ended, exit 0, 2 lines sent to the AI
```

The AI gets the same output. On `n` it gets "refused", and nothing runs.

## How it works

```mermaid
flowchart LR
  ai["AI tool with the skill"]
  api["Controller"]

  subgraph host["Host: Linux, plain user"]
    cli["cli-tool"]
    gate{"You: y or n"}
    cmd["The command runs"]
  end

  ai -- "asks, with the session key" --> api
  cli -- "dials out over Tailscale" --> api
  api -. "passes the request on" .-> cli
  cli --> gate
  gate -- "y" --> cmd
```

Three parts:

- **The cli-tool** runs on the host. It shows each request, asks you, and runs what you approve. One file, no install.
- **The controller** is what the AI calls. It passes each request to the host and the answer back.
- **The skill** teaches the AI how to ask.

## Try it on one machine

Both programs run on the same machine and talk over localhost. Nothing leaves the machine. You need no Tailscale and no auth keys.

**1. Install both programs**

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- all
```

**2. Start the controller**

In terminal 1:

```
gangway-controller -local
```

**3. Start a session**

In terminal 2, with a deck: the folder that a command may reach, here `/var/log` to read.

```
gangway --local --deck /var/log:r
```

It prints a line such as `/gangway:board http://127.0.0.1:8642 gw_4f9c…`.

**4. Send a command**

Paste the line to an AI that has the skill: see [Add skill to Claude Code](#add-skill-to-claude-code). Or send a command by hand, from a third terminal.

Set the address and the key from the printed line:

```
GW=http://127.0.0.1:8642
KEY=gw_4f9c…
```

Say hello, once. The answer holds a `caller_token`:

```
curl -sS -X POST "$GW/v1/hello" -H "Authorization: Bearer $KEY"
CALLER=gwc_81b2…
```

Ask for a command:

```
curl -sS -X POST "$GW/v1/requests" \
  -H "Authorization: Bearer $KEY" -H "Gangway-Caller: $CALLER" \
  -H "Content-Type: application/json" \
  -d '{"kind":"command","command":"uname -a"}'
```

The prompt shows in terminal 2. Press `y`, and the `curl` gets the output.

The whole API, for use by hand, is in [`docs/api.md`](docs/api.md).

## Install with Tailscale

The host is never open to the internet. Each program carries Tailscale inside it and joins your Tailscale network by itself, with no Tailscale install and no root. The host dials out to the controller by its Tailscale name, and the AI calls the controller's API.

**1. Make two auth keys**

In the Tailscale admin page, make two auth keys. The one for the controller: reusable and not ephemeral. The one for the hosts: reusable and ephemeral, with a tag that your Tailscale rules let reach the controller and nothing else.

**2. Set up the controller**

On the controller machine, install it:

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh -s -- controller
```

Store the controller's key, once. Then start it:

```
gangway-controller login
gangway-controller
```

The API answers on this machine only, at `127.0.0.1:8642`. For an AI on another machine, see [Reach the controller from another machine](#reach-the-controller-from-another-machine).

**3. Set up each host**

On the host, install the cli-tool:

```
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kdop/gangway/main/install.sh | sh
```

Store the hosts' key, once. Then start a session:

```
gangway login
gangway --deck /var/log:r --deck ~/app:rw
```

A session needs at least one deck: a folder that a command may reach. A deck is a full path, a colon and a mode. `:r` lets a command read what is there and run it. `:rw` lets it write there too. A command then reaches the decks, the system folders it needs to run, and nothing else: not your home folder, not `/etc`, not the terminal. The kernel keeps this wall, with Landlock, so it needs a kernel from 6.2 on. The terminal shows the decks when the session starts.

A safe habit: give a wide folder as `:r`, and `:rw` only to the folder you work on. A deck on your whole home folder opens the auth key and the `gangway` program to every command. The cli-tool warns you at the start when a deck does that.

To use the same decks at every start, write them into `~/.config/gangway/settings`, one on a line:

```
DECK = /var/log:r
DECK = ~/app:rw
```

When `--deck` is given, only the decks of the options count, and the ones of the file do not.

Each session also gives its commands a temp folder of their own, named in `TMPDIR`. The rest of `/tmp` is shut unless a deck names it.

With no deck at all the cli-tool does not start a session, and says so. A deck whose folder is not there is skipped, and the terminal names it.

To add a deck while a session is live, press `d`, type the deck and press Enter. It holds from the next command on, for that session only. Ctrl+C drops the line. Only you can do this: the AI cannot ask for a deck.

For another length than 30 minutes: `gangway --length 45m`.

**4. Paste the line to the AI**

Paste the line it prints to an AI that has the skill: see [Add skill to Claude Code](#add-skill-to-claude-code).

A Tailscale that is already on the machine is left alone.

To cap how long a session on a host may last, extensions included: as root, write `SESSION_MAX = 2h` into `/etc/gangway/settings`. Root must own the folder and the file, and nobody else may be able to write them. With no such file there is no cap.

The log of a session is a text file in a new folder under the temp folder. The terminal shows its path when the session starts and when it ends. The cli-tool does not delete it, but the system empties the temp folder, on many hosts at every start.

Until pairing is built, any device that your Tailscale rules let reach the controller can start a session of its own. The rules are the guard.

## Reach the controller from another machine

> You can skip this if the AI runs on the controller machine.

The controller's API answers on its own machine only, at `127.0.0.1:8642`. For an AI on another machine, you choose how to open it. Two common ways:

- **A reverse proxy with HTTPS**, such as nginx or Caddy, that passes the calls on. Start the controller with `-public-address https://controller.example`, so the paste line carries that address.
- **An SSH tunnel** from the AI machine: `ssh -L 8642:127.0.0.1:8642 controller.example`. The paste line then works as it is.

With nginx:

```
server {
    server_name {{ DOMAIN }};

    add_header Strict-Transport-Security "max-age=15768000;" always;

    location / {
        proxy_pass {{ PROXY_PASS_LISTENTING_ADDR }};
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # A call stays open until the person at the host answers y or n.
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
        proxy_buffering off;
    }
}
```

`{{ DOMAIN }}` is the name of the controller machine, such as `controller.example`. `{{ PROXY_PASS_LISTENTING_ADDR }}` is where the controller listens: `http://127.0.0.1:8642`.

The block has no HTTPS lines yet. Add your own, or let `certbot --nginx` add them.

The hosts do not go through any of this. They reach the controller over Tailscale.

## Add skill to Claude Code

Run this once:

```
/plugin install gangway --marketplace kdop/gangway
```

The skill is then `/gangway:board`, which is how the paste line starts. So a pasted line runs the skill at once.

To get a newer skill later: `/plugin marketplace update gangway`.

## More on installing

### System requirements

Both programs run on **Linux**, on x86_64 or aarch64. You need no root. The host of the cli-tool needs a kernel from 6.2 on, with Landlock switched on, as it is on the usual systems.

### Read the script first, or install a set version

> You can skip this if the latest release is all you want.

To read the script before it runs:

```
curl --proto '=https' --tlsv1.2 -fsSL -o install.sh https://raw.githubusercontent.com/kdop/gangway/main/install.sh
less install.sh
sh install.sh
```

To install a set version, of the cli-tool or of the controller:

```
sh install.sh v0.1.0
sh install.sh controller v0.1.0
```

Each program is one file in `~/.local/bin`, checked against the checksums of its release. The script changes nothing else.

### Build from the source

With Go:

```
./build.sh
```

This puts `gangway` and `gangway-controller` into `build/`. Each is one file that can be copied to another Linux machine as it is.

> The checksum shows the download is whole. It is not a signature: whoever can change a release can change both. The build from the source needs no trust in a release.

### Add to your PATH

If your shell does not find `gangway`, add `~/.local/bin` to your `PATH`:

```
export PATH="$HOME/.local/bin:$PATH"
```

### Update

Run the install command again. It replaces the program.

### Uninstall

The cli-tool, with its stored key and settings:

```
rm ~/.local/bin/gangway
rm -r ~/.config/gangway
```

The controller, with its stored key and its Tailscale identity:

```
rm ~/.local/bin/gangway-controller
rm -r ~/.config/gangway-controller ~/.local/state/gangway-controller
```

The skill, in Claude Code:

```
/plugin uninstall gangway@gangway
/plugin marketplace remove gangway
```

## Known limits

- **A command you approved can make later commands run without your approval.** A command runs as you, on your terminal. It can write on the screen of the cli-tool and cover a real prompt with other text. On a kernel that allows it, or inside `tmux` or `screen`, it can press a key for you. It can replace the cli-tool file, so the next start runs another program. Read every command to its end, refuse one you do not understand, and use Gangway only on a machine you can afford to lose. Read more: [SECURITY.md](SECURITY.md#known-holes).
- **Decks narrow that, and do not end it.** A command cannot write on the terminal, and cannot replace the cli-tool file unless a deck holds it. But all that a deck holds is open. A command can ask a program that already runs outside the wall, such as `docker` or `systemctl`, to do the work. It can see that a file outside the decks is there, and change the rights of such a file. The network is not walled. A tool that is not in a system folder, such as one in `~/.local/bin`, runs only when a deck holds it, and `sudo` does nothing.
- **AI on the web cannot use it as it is.** The AI must be able to send a POST request with the key in a header. A tool with a shell can, such as Claude Code. A chat on the web usually can only read a web address.
- **No throttling, DDOS protection of any kind is implemented yet.

## No guarantees

This software is provided "as is", with absolutely no guarantees of any kind. It runs commands on your machines. You use it at your own risk. The [license](LICENSE) has the full text.

## License

[MIT](LICENSE)
