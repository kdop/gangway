// Package start is the beginning and the end of the program: the checks,
// the edges, the loop, the cleaning up. The design is in docs/design.md.
package start

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/kdop/gangway/cli/internal/connection"
	"github.com/kdop/gangway/cli/internal/log"
	"github.com/kdop/gangway/cli/internal/login"
	"github.com/kdop/gangway/cli/internal/loop"
	"github.com/kdop/gangway/cli/internal/network"
	"github.com/kdop/gangway/cli/internal/request"
	"github.com/kdop/gangway/cli/internal/runner"
	"github.com/kdop/gangway/cli/internal/secrets"
	"github.com/kdop/gangway/cli/internal/session"
	"github.com/kdop/gangway/cli/internal/settings"
	"github.com/kdop/gangway/cli/internal/terminal"
	"github.com/kdop/gangway/cli/internal/wall"
	"github.com/kdop/gangway/shared/messages"
)

const sessionKeyBits = 256 // SESSION_KEY_BITS

// Check refuses to go on as root, or with no terminal.
func Check(userID int, inputIsTerminal, outputIsTerminal bool) error {
	if userID == 0 {
		return errors.New("gangway does not run as root: a command approved by mistake would then harm the whole host. Start it as a plain user")
	}
	if !inputIsTerminal || !outputIsTerminal {
		return errors.New("gangway needs a terminal: each command is approved by a key press, so it cannot run in the background or with its input or output sent elsewhere")
	}
	return nil
}

// events carries every event to the one loop.
type events chan func()

func (e events) post(f func()) { e <- f }

// handler hands what the connection hears over to the loop.
type handler struct {
	events events
	l      **loop.Loop
}

func (h handler) Request(req request.Request) { h.events.post(func() { (*h.l).Request(req) }) }
func (h handler) Wait(id string)              { h.events.post(func() { (*h.l).Wait(id) }) }
func (h handler) Stop(id string)              { h.events.post(func() { (*h.l).Stop(id) }) }
func (h handler) Cancel(id string)            { h.events.post(func() { (*h.l).Cancel(id) }) }
func (h handler) SessionEnd(reason string)    { h.events.post(func() { (*h.l).SessionEnd(reason) }) }
func (h handler) Lost(error)                  { h.events.post(func() { (*h.l).Lost() }) }

type timers struct {
	events events
	l      **loop.Loop
}

func (t timers) Start(d time.Duration, number int) {
	time.AfterFunc(d, func() { t.events.post(func() { (*t.l).Timer(number) }) })
}

// sessionTimers are the timers of the session's clock.
type sessionTimers struct {
	events events
	l      **loop.Loop
}

func (t sessionTimers) Start(d time.Duration, number int) {
	time.AfterFunc(d, func() { t.events.post(func() { (*t.l).SessionTimer(number) }) })
}

type clock struct{}

func (clock) Now() time.Time { return time.Now() }

// What the first words after the program's name ask for.
const (
	doSession = iota // a session over Tailscale
	doLocal          // a session in the one-machine mode
	doLogin          // store the Tailscale auth key
)

// Usage is shown when the words after the program's name make no sense.
const Usage = `How to start gangway:
  gangway                    start a session
  gangway login              store the Tailscale auth key of this host, once
  gangway --local [address]  start a session with a controller on this machine, with no Tailscale
With a session:
  --length <time>            how long the session lasts, such as 45m or 2h, in place of SESSION_LENGTH
  --deck <path>:<mode>       a folder that a command may reach, such as /var/log:r to read and run,
                             or /srv/app:rw to write too. Once for each folder. A command reaches
                             the decks and nothing else. A session needs one deck at least, from
                             here or from DECK lines in the settings file`

// Choice is what the words after the program's name ask for.
type Choice struct {
	What int
	// Address is the controller's address in the one-machine mode, empty
	// for its starting address.
	Address string
	// Length is the session's length asked for at start. Zero: none was
	// asked for.
	Length time.Duration
	// Decks are the decks asked for at start. None: a command is not kept
	// inside decks.
	Decks []wall.Deck
}

// Plan reads the words after the program's name.
func Plan(args []string) (Choice, error) {
	bad := func() (Choice, error) { return Choice{}, errors.New(Usage) }
	if len(args) == 1 && args[0] == "login" {
		return Choice{What: doLogin}, nil
	}
	c := Choice{What: doSession}
	local, length := false, false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--local":
			if local {
				return bad()
			}
			local = true
			c.What = doLocal
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				c.Address = args[i]
			}
		case "--length":
			if length || i+1 == len(args) {
				return bad()
			}
			length = true
			i++
			d, err := settings.Time(args[i])
			if err != nil || d <= 0 {
				return Choice{}, errors.New("--length must be a time with a unit, more than zero, such as 45m or 2h\n" + Usage)
			}
			c.Length = d
		case "--deck":
			if i+1 == len(args) {
				return bad()
			}
			i++
			d, err := wall.Parse(args[i])
			if err != nil {
				return Choice{}, fmt.Errorf("--deck %s is not a deck: %w", args[i], err)
			}
			c.Decks = append(c.Decks, d)
		default:
			return bad()
		}
	}
	return c, nil
}

// Run is the whole program. args are the words after the program's name.
// It gives the exit code.
func Run(args []string, stdin, stdout *os.File, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "gangway:", err)
		return 1
	}
	// First of all: from here on no command may reach into this program.
	if !leftOpen() {
		if err := closeToOtherPrograms(); err != nil {
			return fail(err)
		}
	}
	if len(args) > 0 && args[0] == wall.Word {
		return wall.Behind(args[1:])
	}
	choice, err := Plan(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	what, address := choice.What, choice.Address
	in, out := int(stdin.Fd()), int(stdout.Fd())
	check := func() error {
		return Check(os.Geteuid(), terminal.IsTerminal(in), terminal.IsTerminal(out))
	}
	if what == doLogin {
		return runLogin(check, in, stdin, stdout, fail)
	}
	if err := check(); err != nil {
		return fail(err)
	}
	path, err := settings.UserFile()
	if err != nil {
		return fail(err)
	}
	s, err := settings.Load(path)
	if err != nil {
		return fail(err)
	}
	admin, err := settings.LoadAdmin()
	if err != nil {
		return fail(err)
	}
	// Every command runs behind the wall. The decks are the ones of the
	// start options, or with none the ones of the file.
	wanted := choice.Decks
	if len(wanted) == 0 {
		wanted = s.Decks
	}
	if len(wanted) == 0 {
		return fail(fmt.Errorf("no deck was given, so a command could reach nothing. Name each folder a command may reach with --deck, such as --deck /var/log:r, or with a DECK line in %s", path))
	}
	if err := wall.Supported(); err != nil {
		return fail(err)
	}
	around, left := wall.Open(wanted)
	var decks, skipped []string
	for _, d := range wanted {
		if slices.Contains(left, d) {
			skipped = append(skipped, d.String())
		} else {
			decks = append(decks, d.String())
		}
	}
	if len(decks) == 0 {
		return fail(fmt.Errorf("every deck was skipped, because its path is not there: %s. No deck is left, so a command could reach nothing", strings.Join(skipped, ", ")))
	}
	keyFile, _ := secrets.File()
	gangway := own(path, keyFile)
	var open []wall.Deck
	for _, d := range wanted {
		if !slices.Contains(left, d) {
			open = append(open, d)
		}
	}
	warnings := gangway.warnings(open)
	host, _ := os.Hostname()
	asked := s.SessionLength
	if choice.Length > 0 {
		asked = choice.Length
	}
	// The controller is told the length the session really starts with.
	length, _ := admin.Length(asked)

	look := terminal.Detect(os.Getenv, terminal.Columns(out))
	var road network.Network
	var reached string
	if what == doLocal {
		if road, err = network.Local(address); err != nil {
			return fail(err)
		}
		terminal.Banner(stdout, look)
		terminal.Wait(stdout, "Connecting to "+road.Address()+" ...")
		reached = "connected, on this machine only"
	} else {
		if road, err = tailscaleRoad(s, host); err != nil {
			return fail(err)
		}
		terminal.Banner(stdout, look)
		terminal.Wait(stdout, "Joining Tailscale ...")
		reached = "connected over Tailscale"
	}
	if err := road.Join(context.Background()); err != nil {
		return fail(err)
	}
	// Runs last, after the terminal is put back.
	defer road.Leave()

	sess, err := session.New(sessionKeyBits)
	if err != nil {
		return fail(err)
	}

	// The events wait here for the loop. Nothing that posts may be stopped
	// by a slow loop for long, so there is room.
	ev := make(events, 1024)
	var l *loop.Loop

	conn, apiAddress, err := connection.Dial(context.Background(), road.Client(), road.Address(), connection.Start{
		KeyHash: sess.KeyHash(),
		Host:    host,
		Limits: messages.Limits{
			CommandSeconds: int(s.CommandTimeLimit.Seconds()),
			AnswerSeconds:  int(s.QuestionWait.Seconds()),
			MaxWaiting:     s.MaxWaitingRequests,
		},
		LengthSeconds: session.Seconds(length),
		Decks:         decks,
	}, handler{ev, &l})
	if err != nil {
		return fail(fmt.Errorf("cannot reach the controller at %s: %w", road.Address(), err))
	}
	if err := sess.SetAddress(apiAddress); err != nil {
		conn.Close(messages.EndUser)
		return fail(err)
	}

	// No session without a log.
	place := log.Place()
	sessionLog, err := log.Open(place, s.LogFileSize, s.LogFilesKept, clock{})
	if err != nil {
		conn.Close(messages.EndUser)
		return fail(fmt.Errorf("cannot make the log of the session in %s: %w", place, err))
	}
	defer sessionLog.Close()

	// The commands get a temp folder of their own, beside the log. The rest
	// of the temp folder of the host stays shut, the log too.
	temp := filepath.Join(filepath.Dir(sessionLog.File()), "tmp")
	if err := os.Mkdir(temp, 0o700); err != nil {
		conn.Close(messages.EndUser)
		return fail(fmt.Errorf("cannot make the temp folder of the session: %w", err))
	}
	if !around.Add(wall.Deck{Path: temp, Write: true}) {
		conn.Close(messages.EndUser)
		return fail(fmt.Errorf("cannot open the temp folder of the session, %s, to its commands", temp))
	}

	restore, err := terminal.MakeRaw(in)
	if err != nil {
		conn.Close(messages.EndUser)
		return fail(err)
	}
	defer restore()

	l = loop.New(loop.Parts{
		Settings: s,
		Session:  sess,
		Conn:     conn,
		Screen:   stdout,
		Clock:    clock{},
		Starter: &runner.OSStarter{
			Wall: around,
			Temp: temp,
			Out:  func(piece []byte) { ev.post(func() { l.Output(piece) }) },
			Exit: func(code int) { ev.post(func() { l.Exited(code) }) },
		},
		Timers:        timers{ev, &l},
		SessionTimers: sessionTimers{ev, &l},
		Length:        asked,
		Admin:         admin,
		Log:           sessionLog,
		Host:          host,
		Network:       reached,
		Look:          look,
		Decks:         decks,
		Skipped:       skipped,
		Warnings:      warnings,
		AddDeck: func(text string) (string, []string, error) {
			return addDeck(around, gangway, text)
		},
	})

	go readKeys(stdin, ev, &l)

	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	go func() {
		for range signals {
			ev.post(func() {
				l.End(messages.EndUser, terminal.StoppedFromOutside, "Told to stop from outside: the session ends.", "it was told to stop from outside")
			})
		}
	}()

	l.Begin()
	for l.State() != loop.Over {
		(<-ev)()
	}
	return 0
}

// readKeys hands the bytes of the keyboard to the loop. When the keyboard
// is gone, the session ends.
func readKeys(stdin *os.File, ev events, l **loop.Loop) {
	buf := make([]byte, 256)
	for {
		n, err := stdin.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			ev.post(func() { (*l).Input(chunk) })
		}
		if err != nil {
			ev.post(func() {
				(*l).End(messages.EndUser, terminal.TerminalClosed, "The terminal is gone: the session ends.", "the terminal is gone")
			})
			return
		}
	}
}

// tailscaleRoad gives the road over Tailscale, with the auth key of login.
func tailscaleRoad(s settings.Settings, host string) (network.Network, error) {
	file, err := secrets.File()
	if err != nil {
		return nil, err
	}
	key, err := secrets.Load(file)
	if err != nil {
		return nil, err
	}
	return network.Tailscale(network.Config{
		AuthKey:        key,
		Host:           host,
		ControllerName: s.ControllerName,
		JoinTimeout:    s.JoinTimeout,
	}), nil
}

// runLogin is "gangway login".
func runLogin(check func() error, in int, stdin, stdout *os.File, fail func(error) int) int {
	if err := check(); err != nil {
		return fail(err)
	}
	path, err := settings.UserFile()
	if err != nil {
		return fail(err)
	}
	s, err := settings.Load(path)
	if err != nil {
		return fail(err)
	}
	file, err := secrets.File()
	if err != nil {
		return fail(err)
	}
	host, _ := os.Hostname()
	// Raw mode: what is pasted is not shown.
	restore, err := terminal.MakeRaw(in)
	if err != nil {
		return fail(err)
	}
	terminal.Banner(stdout, terminal.Detect(os.Getenv, terminal.Columns(int(stdout.Fd()))))
	fmt.Fprintln(stdout)
	err = login.Run(context.Background(), login.Parts{
		Check:  check,
		Keys:   stdin,
		Screen: stdout,
		File:   file,
		Try: func(ctx context.Context, key string) error {
			road := network.Tailscale(network.Config{AuthKey: key, Host: host, ControllerName: s.ControllerName, JoinTimeout: s.JoinTimeout})
			defer road.Leave()
			return road.Join(ctx)
		},
	})
	restore()
	if err != nil {
		return fail(err)
	}
	return 0
}
