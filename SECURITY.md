# Security

Gangway is experimental. <u>By its nature, it has inherent risks</u>.

In order for this tool to be useful, it has to have read / write access to your computer. You need to assume that the 
remote agent has the same rights and powers as the user running the cli tool. What this means? If you approve the wrong commands a malicious AI can do the following and more:

- **Replace the screen of the cli-tool.** A command can open the terminal itself and write there, past the mark and the cleaning of output. A program it leaves in the background can go on writing after the command ends. It can cover a real prompt with other text, so you approve a command you did not read.
- **Press a key for you.** Where the kernel lets a program put input into its terminal, a command can press `y`. The kernel has a switch for this, `dev.tty.legacy_tiocsti`: where it is `0`, the kernel refuses this. When the cli-tool runs inside `tmux` or `screen`, a command can ask that program to send the key.
- **Replace the cli-tool.** A command can write over `~/.local/bin/gangway`, or add a line to a start file of your shell, so that the next start runs another program.
- **Add an ssh key to the .ssh/authorized_keys**
- **Install malware that can execute well after the session has ended.**
- etc.

All of the above require the user to accept at least one malicious command. To mitigate the risk:
- Read every command to its end.
- Refuse a command you fully or partially do not understand.
- Use Gangway only on a machine you can afford to lose.

## Decks

A session has decks, such as `gangway --deck /var/log:r --deck ~/app:rw`, and a command reaches those folders, the system folders it needs to run, and nothing else. The kernel keeps this wall, with Landlock. Behind it a command cannot write on the terminal of the cli-tool, and cannot read or change a file outside the decks.

The wall does not hold these:

- **All that a deck holds is open.** A deck on your home folder opens the auth key, your ssh keys and the cli-tool file.
- **A program outside the wall can do the work.** A command can ask one that already runs, such as `docker` or `systemctl`. This is tested: on a host with systemd, `systemd-run --user cat <file>` prints a file that no deck holds, since the service manager of the user reads it and not the command.
- **A command can see that a file outside the decks is there, and can change its rights.** It cannot read it or change what is in it.
- **The network is not walled.**
- **A deck on `/` is no wall at all.**

## Report a hole

Use the "Report a vulnerability" button on the Security tab of this repo. The report is private. Do not open a public issue for a hole.
