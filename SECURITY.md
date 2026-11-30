# Security

Gangway runs commands on machines, so a hole in it matters.

Gangway is experimental. It has security holes that are known and not fixed yet: see [Known holes](#known-holes). Do not use it on a machine that matters.

## What keeps it safe

- **The gate is on the host, never in the AI.** The thing being checked is not the checker. A controller that is taken over can only ask.
- **Every command is shown, and needs a `y`.** You approve the exact line that runs.
- **The prompt shows what runs.** A request with a control character or an invisible character is refused before it reaches you.
- **A command cannot reach into the running cli-tool.** The cli-tool closes itself at start. The kernel then refuses a command that tries to attach to it as a debugger, or to write into its memory. It guards the cli-tool only: not the shell, the terminal program or any other program of the user. It does not hold back a program that already ran on the host before the cli-tool started.
- **The host is never open to the internet.** It dials out to the controller over Tailscale, which is built into the program: no root, nothing to install.
- **The session key works for the first AI only.** A copy of the key is of no use to a second caller.
- **Access ends by itself.** A session lasts 30 minutes. Only the person at the terminal can extend it, and no answer means no.
- **An admin can cap it.** Root sets the longest a session may last, in `/etc/gangway/settings`. Nothing below root can raise it.
- **Every session is logged on the host.** Each request, your answer and the output go to a text file that only you can read. No log, no session.
- **Plain user only.** The cli-tool refuses to run as root.

## Known holes

A command runs as the same user as the cli-tool, and on the same terminal. So a command you approved can still do the following. None of it is fixed yet.

- **Write on the screen of the cli-tool.** A command can open the terminal itself and write there, past the mark and the cleaning of output. A program it leaves in the background can go on writing after the command ends. It can cover a real prompt with other text, so you approve a command you did not read.
- **Press a key for you.** Where the kernel lets a program put input into its terminal, a command can press `y`. The kernel has a switch for this, `dev.tty.legacy_tiocsti`: where it is `0`, the kernel refuses this. When the cli-tool runs inside `tmux` or `screen`, a command can ask that program to send the key.
- **Replace the cli-tool.** A command can write over `~/.local/bin/gangway`, or add a line to a start file of your shell, so that the next start runs another program.
- **Reach the programs around the cli-tool.** The cli-tool is closed to a debugger. Your shell and your terminal program are not.

What this means: if you approve one command that you did not read in full, it can approve every later command for you. Until these holes are fixed:

- Read every command to its end.
- Refuse a command you do not understand.
- Use Gangway only on a machine you can afford to lose.

## Report a hole

The known holes above need no report.

Use the "Report a vulnerability" button on the Security tab of this repo. The report is private. Do not open a public issue for a hole.

## What counts

- A command runs without a `y` at the host's terminal.
- The prompt shows another command than the one that runs.
- A command attaches to the running cli-tool as a debugger, or writes into its memory.
- A second caller can use a session.
- A session lives on after its end, or past its maximum.
- The host can be reached from outside the Tailscale network.
- A session key or a Tailscale auth key leaks.

## What to expect

One person maintains Gangway. Every report is read, but no answer time is promised.

Only the newest `main` gets fixes.
