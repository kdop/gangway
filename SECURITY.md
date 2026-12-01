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

## Report a hole

Use the "Report a vulnerability" button on the Security tab of this repo. The report is private. Do not open a public issue for a hole.
