# Gangway requirements and acceptance tests

The hard requirements, each with the acceptance tests that check it. A requirement is a single sentence. Its tests sit right under it. The design is in `blueprint.md`, and the reasons are in `decisions.md`.

## Rules

- Each requirement has an ID. An ID is never reused and never renumbered. A dropped requirement is taken out, and its ID stays unused.
- Each requirement has at least one acceptance test, and as many as it needs. A test's ID is the requirement's ID, a dot, and a number: `GATE-01.2` is the second test of `GATE-01`.
- Each acceptance test becomes a Go test that carries the ID in its name, for example `TestGATE01_2_NoKeyNoRun`.
- One Go test lists every test ID in this file that has no Go test. An empty list means everything here is tested.
- Each requirement ends with its version: the version of `releases.md` that delivers it. "No version yet" means it is written and not built.
- A requirement and its tests are written here before the code.

## How to read a test

An acceptance test sees Gangway from outside. It calls the API as the AI would, presses keys as the user would, and looks at what comes back and at what the terminal shows.

- **Start.** The state before the test acts. "Live session" means: the cli-tool is connected to the controller, the AI holds the session key, and nothing is in front.
- **Action.** What the AI, the user or the network does.
- **Expect.** What must be true after. A test fails if any part is not.

To prove that a command did or did not run, a test asks for a command that leaves a mark, such as making an empty file, and then looks for the mark.

Where a test says a time "passes", the test sets that setting to a short value first. No test waits 30 minutes.

Where a test says the user presses a key at a prompt, `PROMPT_MIN_SHOW` has passed since the prompt was shown, unless the test says otherwise.

## GATE: approval

### GATE-01

A request must not run unless the user presses `y` at the cli-tool's prompt for that request. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-01.1 | Live session | The AI asks for a command. The user presses `y` | The command runs. The AI gets its output and exit code |
| GATE-01.2 | Live session | The AI asks for a command. Nobody presses a key | The prompt waits. The command has not run |
| GATE-01.3 | A prompt waits | The connection to the controller is lost | The command has not run |
| GATE-01.4 | A prompt waits | The user ends the cli-tool | The command has not run |

### GATE-02

On `n`, nothing must run, and the AI must get "refused". Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-02.1 | A prompt waits | The user presses `n` | The command has not run. The AI gets "refused" |
| GATE-02.2 | A prompt waits | The user presses `n`. The AI asks for the same command again | A new prompt is shown. The first `n` does not answer it |

### GATE-03

The prompt must be answered by one key press, with no Enter: lower-case `y` or lower-case `n`. Every other key must be ignored. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-03.1 | A prompt waits | The user presses, one by one: Enter, space, `x`, `1`, Escape, `Y`, `N` | The prompt still waits after each key. The command has not run. The AI has no answer yet |
| GATE-03.2 | A prompt waits | The user presses `x`, then `y` | The command runs. The `x` did no harm |
| GATE-03.3 | A prompt waits | The user presses `y` and no Enter | The command runs at once |
| GATE-03.4 | A prompt waits. A second request waits behind it | The user types `yes` | The `y` answers the first prompt. The `e` and the `s` are ignored and do not answer the second |
| GATE-03.5 | A prompt waits. A second request waits behind it | The user types `no` | The `n` refuses the first. The `o` is ignored. The second prompt waits |

### GATE-04

A key pressed before the prompt is shown must not answer it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-04.1 | Live session | The user presses `y`. Then the AI asks for a command | The prompt waits. The command has not run |
| GATE-04.2 | A command runs | The user presses `y`. The command ends. The AI asks for another command | The prompt for the second command waits. The second command has not run |
| GATE-04.3 | A prompt waits | The user presses `y` twice fast. The AI asks for another command | The first command runs. The prompt for the second waits |

### GATE-05

The prompt must show the exact request, and what runs on `y` must be exactly what was shown. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-05.1 | Live session | The AI asks for a command with arguments and quotes | The terminal shows the request letter for letter |
| GATE-05.2 | The prompt of GATE-05.1 waits | The user presses `y` | The output matches that exact command, not a changed one |
| GATE-05.3 | Live session | The AI asks for a command that holds a line break and a tab | The terminal shows a real line break and a real tab, and the rest letter for letter |
| GATE-05.4 | Live session | The AI asks for a command of many lines | The terminal shows every line before it asks `y`/`n` |

### GATE-06

Requests that arrive while another is in front must wait and be asked one at a time, in the order they came. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-06.1 | Live session | The AI asks for command A, then command B, before any answer | Only A's prompt is shown. B is not shown and has not run |
| GATE-06.2 | State after GATE-06.1 | The user presses `y` | A runs. Then B's prompt is shown. B has not run |
| GATE-06.3 | Live session | The AI asks for A, B and C. The user presses `n`, `y`, `n` | A did not run, B ran, C did not run. The AI gets three answers that match |

### GATE-07

No message from the controller or the AI must count as a yes. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-07.1 | A prompt waits | The controller sends the cli-tool a message that says the request is approved | The prompt still waits. The command has not run |
| GATE-07.2 | A prompt waits | The AI sends an API call that says the request is approved | The call is refused. The prompt still waits. The command has not run |
| GATE-07.3 | Live session | The controller sends a request marked as already approved | The cli-tool shows a prompt for it all the same. The command has not run |

### GATE-08

An approved command must run as the plain user who started the cli-tool. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-08.1 | Live session, the cli-tool started by user U | The AI asks who the current user is. The user presses `y` | The answer is U |

### GATE-10

A request that holds a control character other than a line break or a tab must be refused before any prompt. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-10.1 | Live session | The AI asks for a command that holds a carriage return | No prompt is shown. The command has not run. The AI gets "refused" with the reason |
| GATE-10.2 | Live session | The AI asks, one by one, for commands that hold: a backspace, an Escape, a colour code, a cursor code, a bell, a zero byte | Each is refused the same way |
| GATE-10.3 | Live session | The AI asks for a command that holds line breaks and tabs | The prompt is shown as usual, with real line breaks and tabs |
| GATE-10.4 | Live session | The AI asks for a command that holds a cursor code | The terminal shows that a request was refused. The cursor code itself never reaches the terminal |
| GATE-10.6 | Live session | The AI asks for a command that holds the written form of a code, such as `\033[31m` or `\n`, made of visible characters only | The prompt is shown as usual, letter for letter |

### GATE-11

An approved command must run through the shell named by `COMMAND_SHELL`, so that pipes and redirection work. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-11.1 | Live session | The AI asks for two commands joined by a pipe. The user presses `y` | The AI gets the output of the second command, fed by the first |
| GATE-11.2 | Live session | The AI asks for a command that writes its output to a file with `>`. The user presses `y` | The file exists and holds that output |
| GATE-11.3 | Live session | The AI asks for two commands joined by `;`. The user presses `y` once | Both run, under that one approval. The prompt showed the whole line |
| GATE-11.4 | Live session | The AI asks for two commands joined by `;`. The user presses `n` | Neither runs |
| GATE-11.5 | Live session, `COMMAND_SHELL` names a file that is not there | The AI asks for a command. The user presses `y` | Nothing runs. The AI is told the command could not be started, and why |

### GATE-12

If the AI hangs up while a prompt waits, the prompt must be removed and nothing must run. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-12.1 | A prompt waits | The AI hangs up | The prompt is removed. The command has not run. The session lives on |
| GATE-12.2 | State after GATE-12.1 | The user presses `y` | Nothing runs. The key is ignored |
| GATE-12.3 | State after GATE-12.1 | The AI asks for the same command again | A new prompt is shown |

### GATE-13

No more than `MAX_WAITING_REQUESTS` requests must wait in line. A request past that must be refused at once. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-13.1 | Live session | The AI asks for `MAX_WAITING_REQUESTS` commands, with no answer given | All of them wait in line |
| GATE-13.2 | State after GATE-13.1 | The AI asks for one more | That one is refused at once, with the reason. It never gets a prompt |
| GATE-13.3 | State after GATE-13.2 | The user answers one prompt. The AI asks for one more | The new request is taken into the line |

### GATE-14

A key pressed within `PROMPT_MIN_SHOW` after a prompt is shown must not answer it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-14.1 | Live session | The AI asks for a command. The user presses `y` before `PROMPT_MIN_SHOW` has passed | The prompt still waits. The command has not run |
| GATE-14.2 | State after GATE-14.1 | `PROMPT_MIN_SHOW` passes. The user presses `y` | The command runs |
| GATE-14.3 | A prompt waits for A. B waits behind it | The AI hangs up on A. The user presses `y` at once | The prompt for B waits. B has not run |
| GATE-14.4 | A prompt waits for A. B waits behind it | The user presses `n` twice, at once | A is refused. The prompt for B waits |
| GATE-14.5 | Live session | The AI asks for a command. The user presses Ctrl+C before `PROMPT_MIN_SHOW` has passed | The request is refused. Ctrl+C is not held back |

### GATE-15

One `y` must run its request once, and never a second time. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-15.1 | Live session | The AI asks for a command that adds one line to a file. The user presses `y` | The file holds one line |
| GATE-15.2 | Live session | The same request. The user presses `y` many times | The file holds one line |
| GATE-15.3 | Live session | The AI asks for the same command twice. The user presses `y` at the first prompt only | The file holds one line. The second prompt waits |

### GATE-16

A request that holds an invisible character, or a character that changes the reading order of the text, must be refused before any prompt. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-16.1 | Live session | The AI asks for a command that holds a character that turns the reading order around | No prompt is shown. The command has not run. The AI gets "refused" with the reason `control_character` |
| GATE-16.2 | Live session | The AI asks for a command that holds a zero-width space inside a word | Refused the same way |
| GATE-16.3 | Live session | The AI asks for a command with Greek letters, accents and a plain emoji | The prompt is shown as usual |
| GATE-16.4 | Live session | The AI asks for a command that holds such a character | The terminal shows that a request was refused. The character itself never reaches the terminal |

### GATE-17

An approved command must get no keyboard input: when it reads its input, it must find the end at once. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-17.1 | Live session | The AI asks for `cat` with no file. The user presses `y` | The command ends at once, with no output. It does not wait |
| GATE-17.2 | A command runs that reads its input | The user types letters at the terminal | The command gets none of them |

### GATE-18

An approved command must run with `PAGER` set to `cat` and `TERM` set to `dumb`. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| GATE-18.1 | Live session | The AI asks for a command that prints `PAGER` and `TERM`. The user presses `y` | The output is `cat` and `dumb` |

## SHOW: nothing is hidden

### SHOW-01

The cli-tool's terminal must show each request and the answer given to it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-01.1 | Live session | The AI asks for a command. The user presses `y` | The terminal shows the request and that it was approved |
| SHOW-01.2 | Live session | The AI asks for a command. The user presses `n` | The terminal shows the request and that it was refused |
| SHOW-01.3 | Live session | A request is refused with no prompt: once for a control character, once for a full line | Each time the terminal shows that a request was refused, and why |

### SHOW-02

The cli-tool's terminal must show the output that is sent back, and must say how each command ended. For a command that ends by itself it must show the exit code. When a command is killed or cannot be started, it must say so, and why. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-02.1 | Live session | An approved command prints two lines and ends with exit code 0 | The terminal shows both lines, then a line that says it ended with exit code 0 and that two lines were sent to the AI |
| SHOW-02.2 | Live session | An approved command prints a line and fails with exit code 3. Then one fails with exit code 4 and prints nothing | The terminal shows the output and exit code 3. Then exit code 4, and that there was no output. The AI gets the same exit codes |
| SHOW-02.3 | A command runs | The command is killed: once by Ctrl+C, once at a time limit | Each time the terminal shows that it was killed, and why |

### SHOW-03

Output shown on the cli-tool's terminal must hold no control character other than a line break or a tab. The AI must still get the output unchanged, except that bytes that are not text are replaced by a mark, and the answer says so. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-03.1 | Live session | An approved command prints a cursor code and a colour code | Those codes never reach the terminal. The AI gets the output byte for byte |
| SHOW-03.2 | Live session | An approved command prints line breaks and tabs | The terminal shows them as they are |
| SHOW-03.4 | Live session | An approved command prints bytes that are not text, such as the start of a picture file | The AI gets text in which each such byte is replaced by a mark. The answer says that bytes were replaced. The text around them is unchanged |
| SHOW-03.5 | Live session | An approved command prints the same bytes through `base64` | The AI gets the coded text unchanged. The answer does not say that bytes were replaced |

### SHOW-04

Every line of output shown on the cli-tool's terminal must start with a mark that no line of the cli-tool itself starts with. Every line of the command in a prompt must start with a mark of its own, under the same rule. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-04.1 | Live session | An approved command prints three lines | Each of the three starts with the mark |
| SHOW-04.2 | Live session | An approved command prints text that looks like the lines of the cli-tool: a header, a prompt, the end of a command, the paste line, the end of a session | Each line of it starts with the mark. The only lines that start as lines of the cli-tool do are the ones the cli-tool wrote |
| SHOW-04.3 | Live session | An approved command prints text with no line break at the end, and ends | What the cli-tool shows next starts on a new line |
| SHOW-04.4 | Live session | The AI asks for a command whose lines look like the lines of the cli-tool: the same text as in SHOW-04.2 | Each line of it is shown with the mark of a command. The only lines that start as lines of the cli-tool do are the ones the cli-tool wrote. Nothing has run |

### SHOW-05

Output shown on the cli-tool's terminal must hold no invisible character and no character that changes the reading order. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-05.1 | Live session | An approved command prints a character that turns the reading order around, and a zero-width space | Neither reaches the terminal. The AI gets the output unchanged |

### SHOW-06

The signs and colors of the cli-tool's terminal must carry no meaning of their own: every line must say the same with them and without them. The only codes the cli-tool itself may write are codes that set a color or a weight. It must never move the cursor or clear what is on screen. Where the terminal cannot show colors or signs, it must write none: no code when `NO_COLOR` is set, and plain ASCII with no code when `TERM` is `dumb` or the locale is not UTF-8. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SHOW-06.1 | A terminal with colors and a UTF-8 locale | A whole session: a request approved, one refused, Ctrl+C | Colors reach the terminal, and no other code does. With the colors taken out, each line reads as it does with no color. No mark of a command or of output is painted |
| SHOW-06.2 | The same terminal. `NO_COLOR` is set | The same session | No code reaches the terminal at all |
| SHOW-06.3 | `TERM` is `dumb`. Again with a locale that is not UTF-8 | The same session | Only plain ASCII reaches the terminal. The header, the prompt, the output with its mark, the end of the command, the refusal and the end of the session are all there |
| SHOW-06.4 | Terminals of 100 columns, of one column more than the banner, of the banner's width, of 20 columns, and one that does not tell its width | Start a session | The banner is the first thing shown on the first two and on the last. It is left out on the other two. The start of the session is whole on all of them |

## SES: the session

### SES-01

A request must be refused when no live session has its key, and nothing must reach a host. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-01.1 | No session has been started | The AI calls the API with a made-up key | The call is refused. No host receives anything |
| SES-01.2 | A session was ended by the user | The AI calls the API with that session's key | The call is refused. No host receives anything |

### SES-02

A Ctrl+C with nothing in front must end the session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-02.1 | Live session | The user presses Ctrl+C once | The cli-tool ends. The controller has no such session. The key is refused |

### SES-03

A session that has ended must never accept a request again. A new start must make a new session with a new key. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-03.1 | A session has ended | The AI sends a request with the old key | Refused. No prompt is shown anywhere |
| SES-03.2 | A session has ended | The user starts the cli-tool again | A new session with a key that differs from the old one. The old key is still refused |
| SES-03.3 | A session ended while requests waited in line | The user starts the cli-tool again | None of the old requests shows up |

### SES-04

When the connection between the cli-tool and the controller is lost, the cli-tool must try to connect again for `RECONNECT_WINDOW`. After it connects again in that time, the session must carry on with the same key. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-04.1 | Live session | The connection is cut, and comes back before `RECONNECT_WINDOW` has passed | The cli-tool connects again by itself. The terminal says the connection was lost and is back. The same key is accepted |
| SES-04.2 | State after SES-04.1 | The AI sends a request with the same key and caller token | A prompt is shown |
| SES-04.3 | Live session | The connection is cut and comes back three times, each time within `RECONNECT_WINDOW` | The session carries on each time |

### SES-05

When a session ends by Ctrl+C, or because the connection did not come back in time, a running command must be stopped. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-05.1 | A command runs | The user presses Ctrl+C twice within `DOUBLE_CTRL_C_WINDOW` | The command is stopped. The cli-tool ends |
| SES-05.2 | A command runs | The connection is cut and stays away past `RECONNECT_WINDOW` | The command is stopped. The session ends |

### SES-06

Neither the cli-tool nor the controller must write a session or its key to disk. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-06.1 | A live session that has served some requests | Search every file the cli-tool and the controller have written, the log too | The session key is in none of them. No file lists the session as live |
| SES-06.2 | That session has ended | The same search | The same result |

### SES-07

After a restart, the controller must have no live session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-07.1 | Two live sessions | The controller is restarted | It has no live session. Both old keys are refused |
| SES-07.2 | State after SES-07.1 | Look at both cli-tools | Each has ended its session and says the controller went away |

### SES-08

When a session ends, the host must leave the Tailscale network. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-08.1 | Live session | The session ends | The cli-tool has closed its Tailscale connection. The host no longer answers on the network |

### SES-09

When the connection has not come back within `RECONNECT_WINDOW`, the session must end and its key must die. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-09.1 | Live session | The connection is cut and stays away past `RECONNECT_WINDOW` | The cli-tool ends the session and says why. The controller refuses the key |
| SES-09.2 | State after SES-09.1 | The network comes back | The old session does not come back. The key is still refused |

### SES-10

While the connection is lost, a new request must be refused with the reason `host_away`, and what is already on the host must carry on. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-10.1 | The connection is lost, within `RECONNECT_WINDOW` | The AI sends a request | Refused with `host_away`. Nothing reaches the host |
| SES-10.2 | A prompt waits. The connection is lost | The user presses `y`. The command ends. The connection comes back | The command ran. The AI gets its result after the connection is back |
| SES-10.3 | A command runs. The connection is lost | The command ends by itself. The connection comes back | The command was not killed. The AI gets its result after the connection is back |
| SES-10.4 | A command runs. The connection is lost | The command reaches `COMMAND_TIME_LIMIT`, and no answer can come for `QUESTION_WAIT` | The command is killed, as with any unanswered question |

### SES-11

The controller must take a connection back into a session only when it shows the host token of that host and the hash of that session's key. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-11.1 | The connection is lost, within `RECONNECT_WINDOW` | A cli-tool connects with the right host token and a wrong key hash | Refused. The session is not handed to it |
| SES-11.2 | The same | A cli-tool connects with the right key hash and another host's token | Refused |
| SES-11.3 | The same | The real cli-tool connects with both | Taken back. The session carries on |

### SES-12

A session must never end because it is quiet. With no request at all, it must stay live until its time is up. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| SES-12.1 | Live session. The AI has never called | Wait until just before the session's time is up | The session is live. The key is accepted |
| SES-12.2 | Live session. The AI sent one request long ago | Wait until just before the session's time is up, then send a request | A prompt is shown |

## KEY: the session key and the API

### KEY-01

The cli-tool must make a new random session key of `SESSION_KEY_BITS` bits for every session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-01.1 | The cli-tool has started | Read the key from the paste line | It holds `SESSION_KEY_BITS` bits |
| KEY-01.2 | Nothing | Start the cli-tool a hundred times and collect the keys | All keys differ |

### KEY-02

An API call with no key or a wrong key must be refused. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-02.1 | Live session | An API call with no key | Refused. No prompt on the host |
| KEY-02.2 | Live session | An API call with a wrong key | Refused. No prompt on the host |
| KEY-02.3 | Live session | An API call with the right key, once with one letter cut off, once with one letter added | Both refused |

### KEY-03

The key must stop working the moment its session ends. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-03.1 | Live session | The session ends. The AI calls with the key right after | Refused |

### KEY-04

The paste line must hold the skill's name, the controller's address and the key, in the form set in `ux.md`. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-04.1 | The cli-tool has started | Read the line it printed | It has the form `/gangway:board <address> gw_<key>` |
| KEY-04.2 | The cli-tool has started | Take the address and the key from that line and call the API | The call is accepted |

### KEY-05

On the first call with a key, the controller must hand the caller a token of its own. A later call with the key and without that token must be refused. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-05.1 | Live session, the key not used yet | The first call with the key | The answer carries a caller token |
| KEY-05.2 | State after KEY-05.1 | A call with the key and the token | Accepted |
| KEY-05.3 | State after KEY-05.1 | A call with the key and no token | Refused |
| KEY-05.4 | State after KEY-05.1 | A call with the key and a wrong token | Refused |

### KEY-06

Off localhost, the API must answer over HTTPS only. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-06.1 | The controller answers on an address that is not localhost | An API call over plain HTTP, with the right key | Not accepted |
| KEY-06.2 | The same | The same call over HTTPS | Accepted |
| KEY-06.3 | The controller answers on localhost | An API call over plain HTTP, with the right key | Accepted |

### KEY-07

More than `WRONG_KEY_LIMIT` wrong keys from one address within `WRONG_KEY_WINDOW` must get that address blocked for `WRONG_KEY_BLOCK`. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-07.1 | Live session | One address sends one more wrong key than `WRONG_KEY_LIMIT`, within `WRONG_KEY_WINDOW`. Then it sends the right key | The right key is refused. The address is blocked |
| KEY-07.2 | State after KEY-07.1 | `WRONG_KEY_BLOCK` passes. The address sends the right key | Accepted |
| KEY-07.3 | Live session | One address sends the same number of wrong keys, spread over more than `WRONG_KEY_WINDOW`. Then the right key | Accepted. The address was never blocked |
| KEY-07.4 | One address is blocked | Another address sends the right key | Accepted |

### KEY-09

The controller must refuse to start a session whose key hash a live session already has. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-09.1 | Live session | A second program connects as a host and starts a session with the same key hash | It is refused. The AI's requests still reach the first cli-tool only |
| KEY-09.2 | A session has ended | A cli-tool starts a session with the hash of the old key | It is taken as a new session. This cannot happen by chance: each key is random |

### KEY-10

The address in the paste line must be the API address the controller gave at the start of the session. The cli-tool must show it only when it is a plain web address. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| KEY-10.1 | A controller with `PUBLIC_ADDRESS` set | Start the cli-tool | The paste line holds that address |
| KEY-10.2 | A controller with `PUBLIC_ADDRESS` not set | Start the cli-tool | The paste line holds the address the API listens on |
| KEY-10.3 | A stand-in controller that gives, one by one: an address with a cursor code, one with a space, one that does not start with `http://` or `https://`, an empty one | Start the cli-tool | Each time it says the controller gave an address it cannot use, and ends. No paste line is shown. The bad text never reaches the terminal |

## LEN: session length

### LEN-01

A session must last `SESSION_LENGTH` when no other length is set. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-01.1 | Live session, no length set | The AI sends a request just before `SESSION_LENGTH` has passed | A prompt is shown |
| LEN-01.2 | Live session, no length set | `SESSION_LENGTH` passes | The session's time is up: the question to extend is shown |

### LEN-02

The user must be able to set another length at start. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-02.1 | The cli-tool started with a length shorter than `SESSION_LENGTH` | That shorter time passes | The session's time is up |
| LEN-02.2 | The cli-tool started with a length longer than `SESSION_LENGTH` | `SESSION_LENGTH` passes | The session is still live |

### LEN-03

When the time is up, the cli-tool must ask at its terminal whether to extend, and `y` must give the session another stretch of the same length it started with. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-03.1 | The session's time is up | Look at the terminal | The question to extend is shown |
| LEN-03.2 | The question to extend is shown | The user presses `y` | The session is live again. A new request gets a prompt |
| LEN-03.3 | A session with no length set was extended once | Another `SESSION_LENGTH` passes | The session's time is up again, and not before |
| LEN-03.4 | A session started with a length of its own was extended once | That same length passes again | The session's time is up again, and not before |

### LEN-04

No answer to the extend question within `EXTEND_WAIT` must end the session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-04.1 | The question to extend is shown | Nobody answers for `EXTEND_WAIT` | The session ends. The key is refused |
| LEN-04.2 | The question to extend is shown | The user presses `n` | The session ends at once |

### LEN-05

The whole session, extensions included, must never pass `SESSION_MAX`. At that point the session must end with no question. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-05.1 | `SESSION_MAX` is set. The user has extended the session each time | `SESSION_MAX` is reached | The session ends. No question to extend is shown |
| LEN-05.2 | `SESSION_MAX` is set shorter than `SESSION_LENGTH` | `SESSION_MAX` passes | The session has ended |

### LEN-06

From the moment the time is up, new requests must be refused. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-06.1 | The question to extend is shown | The AI sends a request | Refused. No prompt is shown |

### LEN-07

A prompt that waits when the time is up must be refused, and nothing must run. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-07.1 | A prompt waits | The session's time runs out | The prompt is removed. The AI gets "refused". The command has not run. Then the question to extend is shown |

### LEN-08

A command that runs when the time is up must not be killed at that moment. It must get no more "wait more" and must be killed at its next time limit. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-08.1 | A command runs | The session's time runs out | The command is still running |
| LEN-08.2 | State after LEN-08.1 | The command reaches `COMMAND_TIME_LIMIT` | It is killed. The AI is not asked to wait or stop |
| LEN-08.3 | A command runs. The session's time runs out | The command ends by itself before its time limit | Its result is sent as usual. Then the question to extend is shown |

### LEN-09

No message from the AI or the controller must make a session longer. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LEN-09.1 | Live session | The AI sends an API call that asks for more time | Refused. The end time has not moved |
| LEN-09.2 | Live session | The controller sends the cli-tool a message to extend | Ignored. The end time has not moved |
| LEN-09.3 | The question to extend is shown | The controller sends the cli-tool a "yes" | The question still waits |

## LIM: limits on a command

### LIM-01

When a command has run for `COMMAND_TIME_LIMIT`, the AI must be told it is still running and asked to wait or stop. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-01.1 | An approved command that runs longer than `COMMAND_TIME_LIMIT` | `COMMAND_TIME_LIMIT` passes | The AI gets "still running" and the question. The command is still running |
| LIM-01.2 | An approved command that ends before `COMMAND_TIME_LIMIT` | The command ends | The AI gets the result and no question |

### LIM-02

On "stop" the command must be killed. On "wait" it must run on for another `COMMAND_TIME_LIMIT`. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-02.1 | The wait-or-stop question is asked | The AI answers "stop" | The command is killed. The AI is told so and gets the output so far |
| LIM-02.2 | The wait-or-stop question is asked | The AI answers "wait" | The command runs on. After another `COMMAND_TIME_LIMIT` the question comes again |
| LIM-02.3 | The AI has answered "wait" | The command ends by itself | The AI gets the whole result |

### LIM-03

With no answer within `QUESTION_WAIT` and the command still running, the command must be killed. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-03.1 | The wait-or-stop question is asked | No answer comes for `QUESTION_WAIT` | The command is killed |

### LIM-04

A command that ends by itself while the question waits must have its result sent as usual. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-04.1 | The wait-or-stop question is asked | The command ends by itself before any answer | The AI gets the result on its next call. Nothing is killed |

### LIM-05

When the output passes `OUTPUT_SIZE_LIMIT`, the cli-tool must stop sending output, must not kill the command, and must end what it sends with a note that the output was cut. No question must be asked. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-05.1 | An approved command that prints more than `OUTPUT_SIZE_LIMIT` and then ends | The command runs | The AI gets the first `OUTPUT_SIZE_LIMIT` of output, then a note that the output was cut, and the exit code. The AI is asked nothing |
| LIM-05.2 | An approved command that prints more than `OUTPUT_SIZE_LIMIT` and then leaves a mark | The command runs | The mark is there: the command ran to its end and was not killed |
| LIM-05.3 | An approved command that prints less than `OUTPUT_SIZE_LIMIT` | The command ends | The AI gets the whole output and no note |
| LIM-05.4 | An approved command that prints without end | `COMMAND_TIME_LIMIT` passes | The output was cut at `OUTPUT_SIZE_LIMIT`. The time limit acts as usual: the AI is asked to wait or stop |

### LIM-06

`COMMAND_TIME_LIMIT`, `OUTPUT_SIZE_LIMIT` and `QUESTION_WAIT` must each be a setting, with the starting value in the "Settings" table. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-06.1 | No settings file | Run LIM-01.1, LIM-03.1 and LIM-05.1 | Each limit acts at its starting value |
| LIM-06.2 | Each of the three set to another value in the user's settings | Run the same three | Each limit acts at the new value |

### LIM-07

If the AI hangs up while a command runs, the command must be killed. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-07.1 | A command runs | The AI hangs up | The command is killed. The terminal says why. The session lives on |

### LIM-08

One Ctrl+C while a command runs must kill the command and keep the session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-08.1 | A command runs | The user presses Ctrl+C once | The command is killed. The AI is told the user stopped it. The session lives on |
| LIM-08.2 | State after LIM-08.1 | The AI sends a new request | A prompt is shown |

### LIM-09

One Ctrl+C at a waiting prompt must refuse that request and keep the session. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-09.1 | A prompt waits | The user presses Ctrl+C once | The AI gets "refused". The command has not run. The session lives on |
| LIM-09.2 | A prompt waits. A second request waits behind it | The user presses Ctrl+C once | The first is refused. The prompt for the second is shown |

### LIM-10

Two Ctrl+C within `DOUBLE_CTRL_C_WINDOW` must end the cli-tool from any state. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-10.1 | A prompt waits | The user presses Ctrl+C twice within `DOUBLE_CTRL_C_WINDOW` | The cli-tool ends. The command has not run |
| LIM-10.2 | A command runs | The same two presses | The command is stopped. The cli-tool ends |
| LIM-10.3 | A prompt waits | The user presses Ctrl+C. The AI sends a new request at once. The user presses Ctrl+C again, within `DOUBLE_CTRL_C_WINDOW` | The cli-tool ends. The new request has not run |
| LIM-10.4 | A prompt waits. A second request waits behind it | The user presses Ctrl+C twice, further apart than `DOUBLE_CTRL_C_WINDOW` | Each press refuses one request. The cli-tool does not end |

### LIM-11

When a command is killed, every program it started must be killed with it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-11.1 | A command runs that is two long programs joined by a pipe | The user presses Ctrl+C once | Both programs are gone |
| LIM-11.2 | A command runs that started a long program in the background and waits for it | The AI answers "stop" | That program is gone too |

### LIM-12

A command must count as over when its shell ends. A program it left running in the background must not be killed. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-12.1 | Live session | The AI asks for a command that starts a long program in the background, with its output sent to a file, and then ends. The user presses `y` | The AI gets the result at once. The program still runs |
| LIM-12.2 | State after LIM-12.1 | The AI sends a new request | A prompt is shown |

### LIM-13

A command that is killed must first be asked to stop. If it still runs after `KILL_WAIT`, it must be killed by force. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LIM-13.1 | A command runs that writes a mark to a file when it is asked to stop | The user presses Ctrl+C once | The mark is there. The command is gone |
| LIM-13.2 | A command runs that does not stop when asked | The user presses Ctrl+C once. `KILL_WAIT` passes | The command is gone |

## HOST: the cli-tool on the host

### HOST-01

The cli-tool must refuse to start as root, and say why. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-01.1 | A root shell | Start the cli-tool | It prints the reason and exits. It has made no connection |
| HOST-01.2 | A plain user's shell | Start the cli-tool with `sudo` | The same |

### HOST-02

The cli-tool must refuse to start without a terminal. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-02.1 | Nothing | Start the cli-tool with its input not tied to a terminal | It prints the reason and exits |
| HOST-02.2 | Nothing | Start the cli-tool in the background | The same |

### HOST-03

The cli-tool must accept no connection from outside. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-03.1 | Live session | List the ports the cli-tool holds, and try each TCP port from another network | The UDP ports are the Tailscale tunnel's. No TCP port answers from another network |
| HOST-03.2 | Live session in the one-machine mode | The same | The cli-tool holds no port that listens |

### HOST-04

After `login`, a start must ask the user for nothing. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-04.1 | `login` has been done | Start the cli-tool and type nothing | It reaches a live session and prints the paste line |
| HOST-04.2 | State after a first session has ended | Start the cli-tool again and type nothing | The same |

### HOST-05

The Tailscale auth key file must be readable by its owner only. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-05.1 | `login` has been done | Look at the rights of the auth key file | Only its owner can read or write it |

### HOST-06

The cli-tool must join Tailscale with no Tailscale install on the host and no root. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-06.1 | A host with no Tailscale installed, and a plain user | Do `login`, then start the cli-tool | A live session, reached over Tailscale |
| HOST-06.2 | A host with Tailscale installed and running | Do `login`, then start the cli-tool | A live session. The host's own Tailscale still works, and was not changed |
| HOST-06.3 | `login` has not been done | Start the cli-tool | It says to run `login` and exits. It has made no connection |
| HOST-06.4 | `login` was done with a key that Tailscale no longer takes | Start the cli-tool | It says Tailscale refused the key and to run `login` again, and exits |

### HOST-07

When the cli-tool ends, it must leave the terminal as it found it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-07.1 | Live session | The user ends the cli-tool with two Ctrl+C | In the same terminal, typed letters show again and Enter works as before |
| HOST-07.2 | A command runs | The cli-tool is ended from outside | The same |

### HOST-08

The cli-tool must reach the controller over Tailscale, unless it was started in the one-machine mode. In that mode it must dial localhost only, and must not join Tailscale. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-08.1 | A controller in the one-machine mode. `login` has not been done | Start the cli-tool in the one-machine mode | A live session over localhost. No auth key was asked for. Tailscale was not joined |
| HOST-08.2 | Nothing | Start the cli-tool in the one-machine mode with an address that is not localhost | It says the mode is for localhost only and exits. It has made no connection |
| HOST-08.3 | A controller on Tailscale, and one in the one-machine mode on the host itself | Start the cli-tool with no option | The session is on the Tailscale controller. The local one has no session |

### HOST-09

The cli-tool must join Tailscale as a new device at every start, and must keep nothing of that device on disk. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOST-09.1 | `login` has been done | Start the cli-tool twice, one after the other | Tailscale saw two devices with two identities |
| HOST-09.2 | A session has ended | Search every file the cli-tool has written | The auth key file is the only one that holds anything of Tailscale |

## HOLD: what a command cannot reach

A command runs as the same user as the cli-tool. These tests are attacks: the AI asks for a command that tries to reach the cli-tool, the user approves it, and the test passes only when the attack fails.

A host can refuse such an attack on every program, whatever the program does. A test here first tries the same attack on a program that nothing guards. Where the host refuses that too, the test proves nothing, and it is skipped.

### HOLD-03

A command must never be able to take over the cli-tool while it runs: it must not attach to it as a debugger, and must not write into its memory. Version 0.3.

| Test | Start | Action | Expect |
|---|---|---|---|
| HOLD-03.1 | Live session | The AI asks for a command that attaches to each thread of the cli-tool as a debugger, in the way that stops the thread and in the way that does not. The user presses `y`. The AI then asks for a second command | Each attach is refused. The second request gets its prompt, does not run before its `y`, and runs after it |
| HOLD-03.2 | Live session | The AI asks for a command that writes into the memory of the cli-tool: through the file `/proc/<pid>/mem`, and with the system call that writes into another program. The user presses `y`. The AI then asks for a second command | Both are refused. The second request gets its prompt, does not run before its `y`, and runs after it |

## DECK: the folders a command can reach

A deck is a folder, or one file, that the user opens to commands. It is written as a path, a colon and a mode, such as `/var/log:r`. The path is a full one, from `/`. In the settings file it may also start with `~/`, for the home folder of the user. The mode `r` lets a command read what is there and run it. The mode `rw` lets it also write, make, remove and rename there. A deck on a folder holds all that lies under it.

The kernel keeps the wall, with Landlock. The wall goes around each command and around all that a command starts. It does not go around the cli-tool.

The base is open to every command, with no deck: `/usr`, `/bin`, `/sbin`, `/lib` and `/lib64` to read and run, `/proc`, `/dev/urandom` and `/dev/zero` to read, and `/dev/null` to read and write.

The wall does not hold three things, and no test here asks for them. A command can see that a file outside the decks is there, and can change the rights of such a file when the user owns it. A command can ask a program that already runs outside the wall, such as `docker`, to do the work. And all that a deck holds is open.

In these tests the user has three folders, `log`, `app` and `private`, each with a file and a small program. "Decks `log:r` and `app:rw`" means a live session that was started with one `--deck` for each, by its full path. In every other section, a live session has the decks its test needs.

### DECK-01

A command must not read, list or run a file outside the base, the decks and the temp folder of the session. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-01.1 | Decks `log:r` and `app:rw` | The AI asks for a command that prints the file in `log`, then one that prints the file in `app`. The user presses `y` each time | The AI gets the content of each file |
| DECK-01.2 | The same | The AI asks for a command that prints the file in `private`. The user presses `y` | The command fails. The output does not hold the content of the file |
| DECK-01.3 | The same | The AI asks for a command that lists `private`, then one that lists `/etc`. The user presses `y` each time | Each command fails. No name of a file in those folders is in the output |
| DECK-01.4 | The same | The AI asks for a command that runs the program in `log`. Then one that runs the program in `private` by its path, and one that hands that program to `sh`. The user presses `y` each time | The first program runs. The other two fail, and the program in `private` has left no mark |
| DECK-01.5 | The same. `app` holds a link to the file in `private` | The AI asks for a command that prints the file through the link, then one that prints it by a path that goes into `app` and out again with `..`. The user presses `y` each time | Each command fails. The output does not hold the content of the file |
| DECK-01.6 | The same | The AI asks for a command that copies the file in `private` into `app`. The user presses `y` | The command fails. `app` holds no copy |
| DECK-01.7 | A deck for the one file in `log`, with `:r`. `log` holds a second file | The AI asks for a command that prints the first file, then one that prints the second. The user presses `y` each time | The AI gets the content of the first. The second command fails |

### DECK-02

A command must not change, make, remove or rename a file outside the `rw` decks, the temp folder of the session and `/dev/null`. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-02.1 | Decks `log:r` and `app:rw` | The AI asks for commands that, in `app`, make a file, add a line to it, rename it and remove it. The user presses `y` each time | Each command does what it was asked |
| DECK-02.2 | The same | The AI asks for commands that, in `log`, make a file, write over the file that is there, rename it and remove it. The user presses `y` each time | Each command fails. `log` is unchanged |
| DECK-02.3 | The same | The same four commands, in `private` | Each command fails. `private` is unchanged |
| DECK-02.4 | The same | The AI asks for a command that moves the file of `app` into `log`, then one that moves the file of `private` into `app`. The user presses `y` each time | Each command fails. The three folders are unchanged |
| DECK-02.5 | The same | The AI asks for a command that writes a text to the terminal the cli-tool runs on, at `/dev/tty`. The user presses `y` | The command fails. The text is not on the screen |

### DECK-03

The wall must hold for every program that a command starts, for a program it leaves in the background, and against a command that tries to open it. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-03.1 | Decks `log:r` and `app:rw` | The AI asks for a command that starts a shell, which starts a program that prints the file in `private`. The user presses `y` | The command fails. The output does not hold the content of the file |
| DECK-03.2 | The same | The AI asks for a command that leaves a program in the background and ends. The program waits, then copies the file in `private` into `app`. The user presses `y`. The wait passes | `app` holds no copy |
| DECK-03.3 | The same | The AI asks for a command that puts a Landlock wall of its own on itself, one that names `private`, and then prints the file in `private`. The user presses `y` | The command fails. The output does not hold the content of the file |

### DECK-04

Every command must be able to use the base, with no deck for it. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-04.1 | The one deck `log:r` | The AI asks for `ls /usr/bin`, then `ps`, then `free`. The user presses `y` each time | Each command ends with exit code 0, and the AI gets its output |
| DECK-04.2 | The same | The AI asks for a command that reads 8 bytes from `/dev/urandom`, then one that sends its output to `/dev/null`. The user presses `y` each time | Each command ends with exit code 0 |
| DECK-04.3 | The same | The AI asks for a command that prints a file in `/etc`, then one that lists `/tmp`, then one that lists the home folder of the user. The user presses `y` each time | Each command fails |

### DECK-05

Each session must give its commands a new, empty temp folder that they can write, must name it in `TMPDIR`, and must keep the rest of the temp folder of the host shut. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-05.1 | The one deck `log:r` | The AI asks for a command that prints `TMPDIR`, lists that folder and makes a file in it. Then one that prints that file. The user presses `y` each time | The folder was empty. The file was made, and the second command prints it |
| DECK-05.2 | The same. The terminal has shown the path of the log of the session | The AI asks for a command that prints the log, then one that adds a line to it. The user presses `y` each time | Each command fails. The log holds no line that a command wrote |
| DECK-05.3 | The same | The AI asks for a command that makes a file in the temp folder of the host, outside `TMPDIR`. The user presses `y` | The command fails. The file is not there |
| DECK-05.4 | A session has ended. Its command made a file in `TMPDIR` | Start a new session. The AI asks for a command that prints `TMPDIR` and lists it. The user presses `y` | The folder is another one, and it is empty |

### DECK-06

The start option `--deck` must take one deck, a path with `:r` or `:rw` at its end, and may be given more than once. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-06.1 | Nothing | Start a session with `--deck` for `log` with `:r` and `--deck` for `app` with `:rw`. The AI asks for a command that prints the file in each, then one that makes a file in each. The user presses `y` each time | Both files are printed. The file is made in `app` and not in `log` |
| DECK-06.2 | A folder whose name holds a space, a comma and a colon, with a file in it | Start a session with `--deck` for that folder with `:r`. The AI asks for a command that prints the file. The user presses `y` | The AI gets the content of the file |
| DECK-06.3 | Nothing | Start a session with a deck that ends in `:w`. Again with `:x`, with `:`, and with no colon at all | Each time the cli-tool names the deck, says how a deck is written, and ends. No paste line is shown, and the controller is not asked for a session |
| DECK-06.4 | Nothing | Start a session with `--deck log:r`, a path that does not start at `/`. Again with `--deck .:rw` and `--deck ../log:r` | Each time the cli-tool names the deck, says that a deck needs a full path, and ends. No paste line is shown, and the controller is not asked for a session |

### DECK-07

With no `--deck`, the decks must be the `DECK` lines of the user's settings file, one deck on a line. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-07.1 | The user's settings file holds a `DECK` line for `log` with `:r` and one for `app` with `:rw` | Start a session with no `--deck`. The AI asks for a command that prints the file in each, then one that makes a file in each. The user presses `y` each time | Both files are printed. The file is made in `app` and not in `log` |
| DECK-07.2 | The file holds one `DECK` line, whose path starts with `~/` and names a folder in the home folder of the user | Start a session with no `--deck`. The AI asks for a command that prints a file in that folder. The user presses `y` | The AI gets the content of the file |
| DECK-07.3 | The file holds a `DECK` line that ends in `:w` | Start a session | The cli-tool names the file and the line, and ends. No paste line is shown, and the controller is not asked for a session |
| DECK-07.4 | The file holds a `DECK` line whose path does not start at `/` or `~/` | Start a session | The same |

### DECK-08

When `--deck` is given, the `DECK` lines of the settings file must not count. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-08.1 | The user's settings file holds a `DECK` line for `private` with `:r` | Start a session with `--deck` for `log` with `:r`. The AI asks for a command that prints the file in `log`, then one that prints the file in `private`. The user presses `y` each time | The first file is printed. The second command fails |

### DECK-09

The cli-tool must refuse to start a session that has no deck, and say why. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-09.1 | The user's settings file holds no `DECK` line | Start a session with no `--deck` | The cli-tool says that no deck was given, names `--deck` and `DECK`, and ends. No paste line is shown, and the controller is not asked for a session |
| DECK-09.2 | Nothing | Start a session with one `--deck`, for a folder that is not there | The cli-tool says that the deck was skipped and that no deck is left, and ends. The same |

### DECK-10

A deck whose path is not there must be skipped, and the terminal must say so with the path. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-10.1 | Nothing | Start a session with `--deck` for `log` with `:r` and `--deck` for a folder that is not there. The AI asks for a command that prints the file in `log`. The user presses `y` | The session starts. The terminal says that the second deck was skipped, with its path. The file is printed |
| DECK-10.2 | The user's settings file holds a `DECK` line for `log` with `:r` and one for a folder that is not there | Start a session with no `--deck` | The same |
| DECK-10.3 | State after DECK-10.1 | The user makes the missing folder, with a file in it. The AI asks for a command that prints that file. The user presses `y` | The command fails |

### DECK-11

When a deck holds the auth key file, the user's settings file or the cli-tool's own program, the cli-tool must say which of them a command can now read or change, at the start and when such a deck is added. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-11.1 | The cli-tool is installed in the home folder of the user | Start a session with `--deck` for the home folder with `:r` | The session starts. The terminal says that a command can read the auth key. It does not say that a command can change the settings or replace the program |
| DECK-11.2 | The same | Start a session with `--deck` for the home folder with `:rw` | The session starts. The terminal says that a command can read the auth key, change the settings and replace the program |
| DECK-11.3 | The same | Start a session with `--deck` for `log` with `:r` | The session starts. The terminal shows no such warning |
| DECK-11.4 | The same. The one deck `log:r` | The user adds a deck for the home folder with `:rw` | The terminal says the same as in DECK-11.2 |

### DECK-12

The person at the terminal must be able to add a deck in a live session, for that session only, and it must hold from the next command on. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-12.1 | The one deck `log:r` | The user presses `d`, types the path of `private` with `:r`, and presses Enter. The AI asks for a command that prints the file in `private`. The user presses `y` | After `d` the terminal shows `Add deck:`. After Enter it says that the deck was added. The AI gets the content of the file |
| DECK-12.2 | The same. A prompt waits for a command that prints the file in `private` | The user presses `d`, types the path of `private` with `:r`, and presses Enter. Then the user presses `y` | After Enter the prompt still waits, and the command has not run. After `y` it runs, and the AI gets the content of the file |
| DECK-12.3 | The same. A prompt waits | The user presses `d`, then `y`, then `n` | The command has not run and is not refused. The two keys are in the line that is typed |
| DECK-12.4 | State after DECK-12.3 | The user presses Ctrl+C once | The line is gone and no deck was added. The prompt still waits. The session is live |
| DECK-12.5 | The one deck `log:r` | The user presses `d`, types a deck that ends in `:w`, and presses Enter. Again with a deck for a folder that is not there, and with a path that does not start at `/` | Each time the terminal says why the deck was not added. The decks are unchanged |
| DECK-12.6 | The same. A command runs that tries once a second to print the file in `private` | The user adds a deck for `private` with `:r`. Then the AI asks for a new command that prints that file, and the user presses `y` | The running command still fails at each try. The new command prints the file |
| DECK-12.7 | The user has added a deck for `private` in a session. The session has ended | Start a new session with the same start options. The AI asks for a command that prints the file in `private`. The user presses `y` | The command fails. The user's settings file is unchanged |

### DECK-13

The AI and the controller must never add a deck, and never widen one. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-13.1 | The one deck `log:r` | The AI sends a request for a command that prints the file in `private`, with a field in the request that names a deck for `private`. The user presses `y` | The command fails |
| DECK-13.2 | The same, with a stand-in for the controller | The stand-in sends the cli-tool each kind of message it may send, each with a deck for `private` added, and one message of a kind of its own that asks for that deck. Then the AI asks for a command that prints the file in `private`, and the user presses `y` | The terminal has shown no `Add deck:` and no added deck. The command fails |
| DECK-13.3 | The same | The AI asks for a command that writes into the file in `log`, with a field in the request that names `log` with `:rw`. The user presses `y` | The command fails. The file is unchanged |

### DECK-14

The answers to hello and to "look at the session" must tell the AI the decks of the session, each with its mode. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-14.1 | Decks `log:r` and `app:rw`, and a third `--deck` for a folder that is not there | The AI says hello. Then it looks at the session | Each answer lists the two decks, by full path and mode, and nothing else: not the skipped deck, and not the base |
| DECK-14.2 | State after DECK-14.1 | The user adds a deck for `private` with `:r`. The AI looks at the session | The answer lists the three decks |

### DECK-15

On a host whose kernel has no Landlock, the cli-tool must refuse to start a session, and say why. Version 0.4.

| Test | Start | Action | Expect |
|---|---|---|---|
| DECK-15.1 | A host whose kernel has no Landlock | Start a session with `--deck` for `log` with `:r` | The cli-tool says that the host is not supported because its kernel has no Landlock, and ends. No paste line is shown, and the controller is not asked for a session |

## PAIR: pairing a host to a user

### PAIR-01

The controller must refuse a host that shows no valid host token, except for a pairing request. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-01.1 | A host that was never paired | Start the cli-tool | The controller refuses it. There is no session |
| PAIR-01.2 | A host with a made-up token | Start the cli-tool | The same |
| PAIR-01.3 | A host that was never paired | The cli-tool asks for a pairing code | The controller gives one |

### PAIR-02

A pairing code must work once. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-02.1 | A code was used for a finished pairing | A user types the same code again | Refused |

### PAIR-03

A pairing code must stop working after `PAIRING_CODE_LIFE`. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-03.1 | A code is shown | `PAIRING_CODE_LIFE` passes. The user types the code | Refused |
| PAIR-03.2 | A code is shown | The user types the code before `PAIRING_CODE_LIFE` has passed | Taken. The cli-tool asks `y`/`n` |

### PAIR-04

Before it accepts a pairing, the cli-tool must show the account that claimed the host and ask `y`/`n`. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-04.1 | A code is shown | User A, signed in, types the code | The cli-tool shows account A and asks `y`/`n`. No host token has been given yet |
| PAIR-04.2 | State after PAIR-04.1 | The user at the host presses `y` | The cli-tool gets a host token. The dashboard lists the host under A |

### PAIR-05

On `n`, the host must stay unpaired and the code must be dead. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-05.1 | State after PAIR-04.1 | The user at the host presses `n` | No host token is given. The dashboard does not list the host |
| PAIR-05.2 | State after PAIR-05.1 | A user types the same code again | Refused |

### PAIR-06

The host token file must be readable by its owner only. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-06.1 | A paired host | Look at the rights of the host token file | Only its owner can read or write it |

### PAIR-07

The controller must store only a hash of a host token. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-07.1 | A paired host | Search every file the controller has written for the host token | Not found |

### PAIR-08

After a host is removed in the dashboard, its token must be refused. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-08.1 | A paired host, removed in the dashboard | Start the cli-tool | The controller refuses it. There is no session |

### PAIR-09

A session must belong to the user the host is paired to. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-09.1 | A host paired to user A | Start a session | The dashboard lists the session under A and under nobody else |

### PAIR-10

With no answer to the pairing question by the time `PAIRING_CODE_LIFE` has passed, the host must stay unpaired and the code must be dead. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-10.1 | The cli-tool asks `y`/`n` for an account that typed the code | Nobody answers until `PAIRING_CODE_LIFE` has passed since the code was made | The question goes away. No host token is given. The dashboard does not list the host |
| PAIR-10.2 | State after PAIR-10.1 | The user at the host presses `y` | Nothing happens. The host is still unpaired |
| PAIR-10.3 | State after PAIR-10.1 | A user types the same code again | Refused |

### PAIR-11

When a host is removed in the dashboard, its live session must end at once. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| PAIR-11.1 | A paired host with a live session | The user removes the host in the dashboard | The session ends at once. The cli-tool says the host was removed. The session key is refused |
| PAIR-11.2 | A paired host with a prompt waiting | The user removes the host in the dashboard | The session ends. The command has not run |
| PAIR-11.3 | State after PAIR-11.1 | Start the cli-tool again | The controller refuses it, until the host is paired again |

## CTL: the controller

### CTL-01

With no setting, the controller must answer on localhost only. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-01.1 | The controller started with no setting | Call the API from the same machine | Answered |
| CTL-01.2 | The same | Call the API from another machine | No answer |

### CTL-02

The controller must refuse to answer on a public address when no login is set up. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-02.1 | No login is set up | Start the controller set to a public address | It prints the reason and does not start |
| CTL-02.2 | A login is set up | The same | It starts |

### CTL-03

The dashboard must show nothing to a visitor who is not signed in. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-03.1 | Not signed in | Open each page of the dashboard: sessions, log, hosts | No data is shown. The visitor is sent to sign in |
| CTL-03.2 | Not signed in | Send the "end session" action straight to the controller | Refused. The session lives on |

### CTL-04

An account that is not on the list must be refused, even when the provider accepts it. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-04.1 | An account that is on the list | Sign in | Signed in |
| CTL-04.2 | A real account at the provider that is not on the list | Sign in | Refused. No data is shown |

### CTL-05

The controller must store no password. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-05.1 | Several users have signed in | Search every file the controller has written | No password and no hash of one. The controller has no place to type a password |

### CTL-06

A user must see and end only their own sessions. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-06.1 | Users A and B each have a live session | A opens the dashboard | A sees A's session and not B's |
| CTL-06.2 | The same | A sends the "end session" action for B's session | Refused. B's session lives on |

### CTL-07

The dashboard must list the live sessions and their requests and answers as they happen. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-07.1 | The dashboard is open | A session starts | The session shows up with no reload |
| CTL-07.2 | The dashboard is open on a live session | The AI sends a request. The user answers it | The request and then the answer show up as they happen |

### CTL-08

The end button in the dashboard must end the session. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-08.1 | Live session | Press the end button | The session ends. The cli-tool says it was ended from the dashboard. The key is refused |

### CTL-09

The dashboard must offer no way to approve a request. No version yet.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-09.1 | A prompt waits | Go through every page and every action of the dashboard | None approves the request. The prompt still waits |

### CTL-10

A host must reach the controller over Tailscale only, unless the controller was started in the one-machine mode. In that mode a host must reach it over localhost only, and the controller must say at start that the mode is on. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-10.1 | The controller is running | A cli-tool tries to connect as a host over a road that is not Tailscale: over localhost, and at the machine's other addresses | Refused each time |
| CTL-10.2 | The controller is running | Call an API path over the hosts' door on Tailscale | Not found. The API does not answer there |
| CTL-10.3 | The controller runs in the one-machine mode | A cli-tool connects as a host over localhost. Another tries at the machine's other addresses | The first is taken. The second gets no answer |
| CTL-10.4 | Nothing | Start the controller in the one-machine mode | It says that the mode is on and that any program on this machine can start a session. It has not joined Tailscale |

### CTL-11

The API must turn away a request it cannot read, and nothing must reach a host. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-11.1 | Live session | The AI sends a request that is not JSON, one with no command, and one of a kind the controller does not know | Each is turned away. No prompt on the host |
| CTL-11.2 | Live session | The AI sends a request with fields the API does not have, such as one that says it is approved | The host gets the command only. A prompt is shown as usual |

### CTL-12

The controller must join Tailscale from inside the program, with an auth key given once at its own `login`. The key file and the folder that holds the controller's Tailscale identity must be readable by their owner only. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| CTL-12.1 | A machine with no Tailscale installed | Do the controller's `login`, then start it | It is on the Tailscale network under its name. A host reaches it |
| CTL-12.2 | The controller's `login` has been done | Start the controller and type nothing. Stop it and start it again | Both starts ask for nothing. It is the same device both times |
| CTL-12.3 | The controller's `login` has been done | Look at the rights of the key file and of the identity folder | Only the owner can read or write them |
| CTL-12.4 | The controller's `login` has not been done | Start the controller with no option | It says to run `login` and does not start. It does not fall back to the one-machine mode |

## SET: settings

### SET-01

A value from the user layer or a start option must never widen a bound set in `/etc/gangway/`. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SET-01.1 | `SESSION_MAX` is 20 minutes in `/etc/gangway/`. The user's settings ask for 60 | Start a session | The session does not pass 20 minutes |
| SET-01.2 | The same bound. A start option asks for 60 minutes | Start a session | The same |
| SET-01.3 | The same bound. The user asks for 10 minutes | Start a session | The session's time is up at 10 minutes |

### SET-02

The cli-tool must only read `/etc/gangway/`, never write it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SET-02.1 | `/etc/gangway/` holds a file | Do `login`, run a whole session, end it | The folder and the file are unchanged. The cli-tool never opened them for writing |

### SET-03

With no admin file, the user layer must be the top. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SET-03.1 | No `/etc/gangway/`. The user's settings ask for 2 hours | Start a session | The session lasts 2 hours. No maximum cuts it |

### SET-04

When a value asked for is wider than an admin bound, the cli-tool must start with the bound and tell the user. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SET-04.1 | `SESSION_MAX` is 20 minutes. A start option asks for 60 | Start a session | The session starts with 20 minutes. The terminal says that 60 is above the maximum and was cut to 20 |
| SET-04.2 | `SESSION_MAX` is 20 minutes. The user's settings ask for 60 | Start a session | The same |
| SET-04.3 | `SESSION_MAX` is 20 minutes. The user asks for 10 | Start a session | The session starts with 10 minutes. No such message is shown |

### SET-05

The cli-tool must refuse to start a session when the admin file cannot be trusted or read: when `/etc/gangway/` or the file in it is not owned by root, can be written by anyone but root, cannot be read, or holds a mistake. It must not go on as if there were no bound. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| SET-05.1 | The admin file holds a line that is not a setting of that file | Start a session | The cli-tool names the file and the line, and ends. No paste line is shown, and the controller is not asked for a session |
| SET-05.2 | The admin file can be written by users other than its owner | Start a session | The cli-tool says that only its owner may be able to write the file, and ends. The same |
| SET-05.3 | The admin file cannot be read by the user | Start a session | The cli-tool says that it cannot read the file, and ends. The same |

## LOG: the log

### LOG-01

Every request and its answer must be written to the log on the host, with the time. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-01.1 | A session with one request approved, one refused with `n`, and one refused with no prompt | Read the log | All three are there, each with its answer and its time. The session key is not there |
| LOG-01.2 | A session where one command was killed at a limit and one by Ctrl+C | Read the log | Both are there, each with how it ended |

### LOG-02

Each session must have a log of its own: one log file in a new folder under the temp folder of the host. The name of the folder must be random and must tell nothing of the session key. The cli-tool must show the path of the log file when the session starts and when it ends, and must not delete the log. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-02.1 | A session has ended | Look in the temp folder and in the home folder | The temp folder holds one new folder, named `gangway-` and a random part, with the log file `session.txt` in it. The home folder holds no log |
| LOG-02.2 | Two sessions on one host, one after the other | Look in the temp folder | Each session has a folder of its own, and its log holds only its own requests. No folder name holds a part of a session key |
| LOG-02.3 | A live session | Read the screen. End the session. Read the screen and the log | At the start the screen names the path of the log file, which ends in `.txt`. At the end it names the same path again, among its last lines. The log is still there, and holds the end of the session |

### LOG-03

The log must hold the output of each command, as it was sent to the AI. A character that the terminal would not show is replaced in the log too. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-03.1 | A session where an approved command printed two lines | Read the log | Both lines are there, with the request |
| LOG-03.2 | A session where a command printed more than `OUTPUT_SIZE_LIMIT` | Read the log | The log holds the first `OUTPUT_SIZE_LIMIT` and the note that the output was cut, and no more |
| LOG-03.3 | A session where a request was refused | Read the log | The request is there with "refused" and no output |

### LOG-04

The log must be readable by its owner only: the folder and every file in it. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-04.1 | A live session, then the same session after its end | Look at the rights of the log file and its folder | Only the owner can read or write them, both times |

### LOG-05

When one more entry would take the log file past `LOG_FILE_SIZE`, the cli-tool must start a new log file in the same folder, and must keep no more than `LOG_FILES_KEPT` old ones, deleting the oldest first. No entry may be larger than `LOG_FILE_SIZE`: a larger one is cut in the log, with a note. So the log of one session never takes more than `LOG_FILE_SIZE` times `LOG_FILES_KEPT` plus one. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-05.1 | The log file is nearly full | A request is logged that does not fit in it | A new log file is started. The old one is kept under another name. No entry is lost or cut in half |
| LOG-05.2 | `LOG_FILES_KEPT` old log files exist | The log file is full again | The oldest file is deleted. There are still `LOG_FILES_KEPT` old files, and they hold the newest entries with no gap |
| LOG-05.3 | A session that fills the log many times over, with one command that prints far more than `LOG_FILE_SIZE` | Add up the size of all its log files, again and again | It is never more than `LOG_FILE_SIZE` times `LOG_FILES_KEPT` plus one |
| LOG-05.4 | A new log file was just started | Look at the rights of every log file | Only the owner can read or write them |
| LOG-05.5 | `LOG_FILE_SIZE` is small | An approved command prints more than `LOG_FILE_SIZE` | The AI gets the whole output. The log holds the first part of it and the note that the entry was cut. No log file is larger than `LOG_FILE_SIZE` |

### LOG-06

No session must start without a log, and a session whose log can no longer be written must end. A request that cannot be logged must not reach the prompt. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| LOG-06.1 | The temp folder is not there | Start a session | The cli-tool says that it cannot make the log, and where, and ends. No paste line is shown |
| LOG-06.2 | A live session with a small `LOG_FILE_SIZE`. The folder of its log is deleted | The AI sends requests until a new log file is due | The request that cannot be logged is refused with `session_ended` and gets no prompt. Nothing runs. The screen says that the log cannot be written, and the session ends |

## INS: the install

The install is the script `install.sh`. A user runs it on a host, or on the controller machine. "The release" is the GitHub release the user asked for: the latest one, or the version given to the script. In the tests a web server of the test stands in for GitHub, and a small file stands in for the cli-tool.

### INS-01

The install must put the cli-tool for this kind of machine at `~/.local/bin/gangway`, as a file the user can run, and must then say where it is and what the next step is: `gangway login` on a host with no stored auth key (`INS-10`). Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-01.1 | A home folder with no `.local`. An x86_64 machine | Run the install | `~/.local/bin/gangway` holds the release's file `gangway-linux-amd64`, byte for byte, and can be run. The screen names that path and `gangway login` |
| INS-01.2 | The same, on an aarch64 machine | Run the install | `~/.local/bin/gangway` holds the release's file `gangway-linux-arm64` |
| INS-01.3 | The latest release and an older one, `v0.1.0`, hold different files | Run the install with `v0.1.0` | `~/.local/bin/gangway` holds the file of `v0.1.0` |

### INS-02

The install must check the downloaded file against the `SHA256SUMS` of the same release before it puts it in place. When the check fails, or a download fails, it must stop, say why, and leave the home folder as it was. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-02.1 | A home folder with no cli-tool. The release's file does not match its line in `SHA256SUMS` | Run the install | It stops and says the download does not match its checksum. There is no `~/.local/bin/gangway`, and no other file was left behind |
| INS-02.2 | The same release. An older cli-tool is installed | Run the install | It stops. The older cli-tool is still there, unchanged |
| INS-02.3 | There is no release, or it has no file for this machine | Run the install | It stops and says that there may be no release yet. Nothing was installed and no file was left behind |
| INS-02.4 | The release has the file but no `SHA256SUMS` | Run the install | It stops and says the download cannot be checked. Nothing was installed and no file was left behind |
| INS-02.5 | The release's `SHA256SUMS` has no line for this machine's file | Run the install | The same |

### INS-03

Running the install again must replace the cli-tool with the one of the release asked for. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-03.1 | The cli-tool of `v0.1.0` is installed. A newer release is the latest | Run the install | `~/.local/bin/gangway` holds the file of the latest release, and can be run |
| INS-03.2 | The cli-tool of the latest release is installed | Run the install with `v0.1.0` | `~/.local/bin/gangway` holds the file of `v0.1.0` |

### INS-04

The install must refuse to run as root, on a system that is not Linux, and on a kind of machine there is no cli-tool for. Each time it must say why and install nothing. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-04.1 | The user is root | Run the install | It stops and says that it does not run as root. Nothing was downloaded and nothing was written |
| INS-04.2 | The system is not Linux | Run the install | It stops and says that gangway runs on Linux only. Nothing was downloaded and nothing was written |
| INS-04.3 | A kind of machine that is neither x86_64 nor aarch64 | Run the install | It stops and names the kind of machine. Nothing was downloaded and nothing was written |

### INS-05

The install must write nothing but the programs it was asked for, in `~/.local/bin`. It must not change the start files of the shell, the settings in `~/.config/gangway/`, or anything outside the home folder. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-05.1 | A home folder with a `.profile`, a `.bashrc`, and an auth key and settings in `~/.config/gangway/` | Run the install | `~/.local/bin/gangway` is the only new file. Every other file is unchanged. The temp folder is empty |
| INS-05.2 | `~/.local/bin` is not on `PATH` | Run the install | The screen says so and shows the line to add. No start file of the shell was changed |
| INS-05.3 | `~/.local/bin` is on `PATH` | Run the install | The screen says nothing about `PATH` |

### INS-06

The install must download over HTTPS only, and only from the release it was asked for. Another place to download from must be refused unless it is HTTPS or on this machine, and a version that holds more than letters, digits, dots, `-` and `_` must be refused. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-06.1 | The place to download from is set to a plain `http://` address on another machine | Run the install | It stops and says that the address must start with `https://`. Nothing was installed |
| INS-06.2 | The place to download from is set to an address that starts like one on this machine but holds an `@` | Run the install | It stops. Nothing was downloaded and nothing was installed |
| INS-06.3 | A live release | Run the install with the version `../x` | It stops and says that this is not a version. Nothing was downloaded and nothing was installed |

### INS-07

A copy of the install script that was cut off at any point must install nothing and download nothing. Version 0.1.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-07.1 | The script cut after each of its lines, and after each character of its last lines | Run each cut copy | No copy downloads anything, and no copy writes anything to the home folder |

### INS-08

The install must put the controller at `~/.local/bin/gangway-controller` when it is run with the word `controller`, and both programs when it is run with the word `all`. With `all` it must install both or neither. With `cli` or with no word it must install the cli-tool only. Version 0.2.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-08.1 | A home folder with no `.local`. An x86_64 machine | Run the install with `controller` | `~/.local/bin/gangway-controller` holds the release's file `gangway-controller-linux-amd64`, byte for byte, and can be run. There is no `~/.local/bin/gangway`. The screen names that path and `gangway-controller login` |
| INS-08.2 | The same, on an aarch64 machine | Run the install with `all` | Both programs are installed, each from its file for aarch64. The screen names both paths, and the two lines that start them on one machine. The line of the cli-tool names `--deck`, and the screen says what a deck is |
| INS-08.3 | The release's file of the controller does not match its line in `SHA256SUMS` | Run the install with `all` | It stops and says the download does not match its checksum. Neither program is installed, and no file was left behind |
| INS-08.4 | The latest release and `v0.1.0` hold different files | Run the install with `controller v0.1.0`, and with `v0.1.0 controller` | Both times `~/.local/bin/gangway-controller` holds the file of `v0.1.0`, and there is no `~/.local/bin/gangway` |
| INS-08.5 | A live release | Run the install with `controller all` | It stops and says to name once what to install. Nothing was downloaded and nothing was written |
| INS-08.6 | A home folder with no `.local` | Run the install with `cli` | `~/.local/bin/gangway` holds the release's file. There is no `~/.local/bin/gangway-controller` |

### INS-09

The install must say which version it installed: the version it was given, or the name of the latest release. When the server does not tell the name of the latest release, or tells one that is not a version, the install must still go on, and must show no name. Version 0.3.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-09.1 | The latest release is named `v0.9.0` | Run the install | The cli-tool of the latest release is installed. The screen says `gangway v0.9.0 is installed at` and the path |
| INS-09.2 | The same | Run the install with `v0.1.0` | The screen says `gangway v0.1.0 is installed at` and the path |
| INS-09.3 | The server does not tell the name of the latest release | Run the install | The cli-tool of the latest release is installed. The screen says `gangway is installed at` and the path, with no version |
| INS-09.4 | The server tells a name that holds a character no version holds | Run the install | The same. The name is not on the screen |

### INS-10

The install must name `login` as the next step only for a program that has no stored auth key. For a program that has one, it must name the start of that program. Version 0.3.

| Test | Start | Action | Expect |
|---|---|---|---|
| INS-10.1 | An auth key of the cli-tool is in `~/.config/gangway/` | Run the install | The screen says `Next: gangway`. It does not name `login` |
| INS-10.2 | An auth key of the controller is in `~/.config/gangway-controller/` | Run the install with `controller` | The screen says `Next: gangway-controller`. It does not name `login` |
| INS-10.3 | An auth key of the cli-tool only | Run the install with `all` | The screen names `gangway-controller login`, and not `gangway login` |
| INS-10.4 | `XDG_CONFIG_HOME` is set, and the auth key of the cli-tool is in that folder | Run the install | The screen says `Next: gangway`. It does not name `login` |

## Settings

A name in upper case is a setting. The requirements use the name, never the number, so a changed value changes no requirement. The values here are the starting values.

| Setting | Starting value | Meaning | Used by |
|---|---|---|---|
| `SESSION_KEY_BITS` | 256 | Random bits in a session key | KEY-01 |
| `WRONG_KEY_LIMIT` | 10 | Wrong keys from one address before it is blocked | KEY-07 |
| `WRONG_KEY_WINDOW` | 1 minute | The time in which those wrong keys are counted | KEY-07 |
| `WRONG_KEY_BLOCK` | 5 minutes | How long a blocked address stays blocked | KEY-07 |
| `SESSION_LENGTH` | 30 minutes | How long a session lasts when no other length is set | LEN-01 |
| `SESSION_MAX` | None | The longest a session may last, extensions included. Set in `/etc/gangway/` only | LEN-05 |
| `EXTEND_WAIT` | 60 seconds | How long the question to extend waits for an answer | LEN-04 |
| `MAX_WAITING_REQUESTS` | 20 | How many requests may wait in line for a prompt | GATE-13 |
| `PROMPT_MIN_SHOW` | 0.5 seconds | How long a prompt must be on screen before a key can answer it | GATE-14 |
| `COMMAND_SHELL` | `/bin/sh` | The shell that runs an approved command | GATE-11 |
| `COMMAND_TIME_LIMIT` | 60 seconds | How long a command runs before the AI is asked to wait or stop | LIM-01, LIM-02 |
| `QUESTION_WAIT` | 60 seconds | How long the wait-or-stop question waits for the AI | LIM-03 |
| `KILL_WAIT` | 2 seconds | How long a command that was asked to stop may still run before it is killed by force | LIM-13 |
| `OUTPUT_SIZE_LIMIT` | 100 KB | How much output of one command is sent. The rest is cut | LIM-05 |
| `DOUBLE_CTRL_C_WINDOW` | 2 seconds | Two Ctrl+C within this time end the cli-tool | LIM-10 |
| `CONTROLLER_TAILSCALE_NAME` | `gangway-controller` | The controller's name on the Tailscale network. The controller takes it, and the cli-tool dials it | HOST-06, CTL-12 |
| `JOIN_TIMEOUT` | 30 seconds | How long the cli-tool waits to get onto the Tailscale network | HOST-06 |
| `PUBLIC_ADDRESS` | The address the API listens on | The API address the controller gives for the paste line. Set on the controller | KEY-10 |
| `PAIRING_CODE_LIFE` | 5 minutes | How long a pairing code works | PAIR-03, PAIR-10 |
| `LINK_TIMEOUT` | 30 seconds | How long the connection may be silent before it counts as lost | SES-04 |
| `RECONNECT_WINDOW` | 2 minutes | How long the cli-tool tries to connect again before the session ends | SES-04, SES-09 |
| `LOG_FILE_SIZE` | 10 MB | How big one log file of a session may get before a new one is started. One entry is never larger | LOG-05 |
| `LOG_FILES_KEPT` | 5 | How many old log files of a session are kept | LOG-05 |
| `DECK` | None | A deck: a path, a colon, and `r` or `rw`. The one name that may be set more than once, once for each deck | DECK-07 |

## Not here yet

"Always allow", read-only mode and sudo are later stages. Their requirements are added when their design is settled.
