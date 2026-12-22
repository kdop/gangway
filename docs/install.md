# Install and run Gangway: the detail

The short way is in the [README](../README.md). This file holds the rest.

## System requirements

Both programs run on **Linux**, on x86_64 or aarch64. You need no root. The host of the cli-tool needs a kernel from 6.2 on, with Landlock switched on, as it is on the usual systems.

## The two auth keys

In the Tailscale admin page, make two auth keys. The one for the controller: reusable and not ephemeral. The one for the hosts: reusable and ephemeral, with a tag that your Tailscale rules let reach the controller and nothing else.

A Tailscale that is already on the machine is left alone.

Until pairing is built, any device that your Tailscale rules let reach the controller can start a session of its own. The rules are the guard.

## Decks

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

## The session

For another length than 30 minutes: `gangway --length 45m`.

The log of a session is a text file in a new folder under the temp folder. The terminal shows its path when the session starts and when it ends. The cli-tool does not delete it, but the system empties the temp folder, on many hosts at every start.

To cap how long a session on a host may last, extensions included: as root, write `SESSION_MAX = 2h` into `/etc/gangway/settings`. Root must own the folder and the file, and nobody else may be able to write them. With no such file there is no cap.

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

## Read the script first, or install a set version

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

## Build from the source

With Go:

```
./build.sh
```

This puts `gangway` and `gangway-controller` into `build/`. Each is one file that can be copied to another Linux machine as it is.

> The checksum shows the download is whole. It is not a signature: whoever can change a release can change both. The build from the source needs no trust in a release.

## Add to your PATH

If your shell does not find `gangway`, add `~/.local/bin` to your `PATH`:

```
export PATH="$HOME/.local/bin:$PATH"
```

## Update

Run the install command again. It replaces the program.

## Uninstall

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

