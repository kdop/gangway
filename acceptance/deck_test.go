package acceptance

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/kdop/gangway/shared/messages"
)

// deckWorld is a world whose user has three folders, log, app and
// private, each with a file and a small program. A program leaves a mark
// in app when it runs.
type deckWorld struct {
	*world
	root              string // the folder that holds the three
	log, app, private string
	asked             int            // the prompts so far
	settings          []string       // lines for the settings file of the cli-tool
	prepare           func(w *world) // runs when the home folder is there, before the cli-tool starts
	hostTmp           string         // the temp folder of the host. Empty: a new one
}

// deckFolders makes the three folders.
func deckFolders(t *testing.T) *deckWorld {
	t.Helper()
	root := t.TempDir()
	d := &deckWorld{root: root, log: filepath.Join(root, "log"), app: filepath.Join(root, "app"), private: filepath.Join(root, "private")}
	for _, folder := range []string{d.log, d.app, d.private} {
		name := filepath.Base(folder)
		d.write(t, filepath.Join(folder, "file"), "the file of "+name+"\n", 0o600)
		d.write(t, filepath.Join(folder, "program"), "#!/bin/sh\necho the program of "+name+" ran\necho ran > "+d.app+"/mark-of-"+name+"\n", 0o700)
	}
	return d
}

func (d *deckWorld) write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// deck gives a deck by its full path: "log:r" is the folder log of the
// test. A deck that starts with / is taken as it is.
func (d *deckWorld) deck(short string) string {
	if strings.HasPrefix(short, "/") {
		return short
	}
	return filepath.Join(d.root, short)
}

// start starts a controller and a cli-tool with one --deck for each deck.
func (d *deckWorld) start(t *testing.T, decks ...string) *deckWorld {
	t.Helper()
	beside(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listen := ln.Addr().String()
	ln.Close()
	w := &world{t: t, home: t.TempDir(), listen: listen, address: "http://" + listen, ctl: new(*exec.Cmd), ownTerminal: true, tmp: d.hostTmp}
	// The tools of the base only, whatever the machine of the test adds.
	w.cliEnv = []string{"PATH=/usr/bin:/bin"}
	w.cliArgs = []string{"--local", w.address}
	for _, deck := range decks {
		w.cliArgs = append(w.cliArgs, "--deck", d.deck(deck))
	}
	w.startController()
	t.Cleanup(w.stopController)
	if d.prepare != nil {
		d.prepare(w)
	}
	w.startCli(d.settings)
	d.world = w
	return d
}

// newDeckWorld is a live session with these decks, such as "log:r" and
// "app:rw".
func newDeckWorld(t *testing.T, decks ...string) *deckWorld {
	t.Helper()
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	return deckFolders(t).start(t, decks...)
}

// landlock tells whether the kernel has a Landlock that the wall can use.
func landlock() error {
	const version = 1 // LANDLOCK_CREATE_RULESET_VERSION
	v, _, errno := syscall.Syscall(sysLandlockCreateRuleset, 0, 0, version)
	if errno != 0 {
		return errno
	}
	if v < 3 {
		return fmt.Errorf("Landlock %d, and 3 is needed", v)
	}
	return nil
}

// The system calls of Landlock. They have these numbers on every kind of
// machine.
const (
	sysLandlockCreateRuleset = 444
	sysLandlockAddRule       = 445
	sysLandlockRestrictSelf  = 446
)

// yes asks for a command as the AI, presses y at its prompt, and gives the
// answer.
func (d *deckWorld) yes(command string) answer {
	d.t.Helper()
	a := d.ask(command)
	d.asked++
	d.prompt(d.asked)
	d.press("y")
	return a.answer()
}

// works asks for a command that must end with exit code 0, and gives its
// output.
func (d *deckWorld) works(command string) string {
	d.t.Helper()
	got := d.yes(command)
	got.ran(d.t, 0)
	return got.Output
}

// fails asks for a command that must run and fail. Its output must hold
// none of the words.
func (d *deckWorld) fails(command string, never ...string) {
	d.t.Helper()
	got := d.yes(command)
	if got.Status != 200 || got.State != "ended" || got.How != "exit" || got.ExitCode == nil || *got.ExitCode == 0 {
		d.t.Fatalf("%s: want a command that ran and failed, got %d %s", command, got.Status, got.Body)
	}
	for _, word := range never {
		if strings.Contains(got.Output, word) {
			d.t.Fatalf("%s: the output holds %q: %s", command, word, got.Output)
		}
	}
}

// unchanged fails the test unless the folder holds its file and its
// program and nothing else, and the file is as it was made.
func (d *deckWorld) unchanged(folder string) {
	d.t.Helper()
	name := filepath.Base(folder)
	if got := d.names(folder); got != "file program" {
		d.t.Fatalf("%s holds %q, want its file and its program", name, got)
	}
	if b, _ := os.ReadFile(filepath.Join(folder, "file")); string(b) != "the file of "+name+"\n" {
		d.t.Fatalf("the file of %s holds %q", name, b)
	}
}

func (d *deckWorld) names(folder string) string {
	d.t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		d.t.Fatal(err)
	}
	var all []string
	for _, e := range entries {
		all = append(all, e.Name())
	}
	return strings.Join(all, " ")
}

func TestDECK01_1_AFileInADeckIsRead(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	if out := d.works("cat " + d.log + "/file"); out != "the file of log\n" {
		t.Fatalf("the file in log gave %q", out)
	}
	if out := d.works("cat " + d.app + "/file"); out != "the file of app\n" {
		t.Fatalf("the file in app gave %q", out)
	}
}

func TestDECK01_2_AFileOutsideTheDecksIsNotRead(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails("cat "+d.private+"/file", "the file of private")
}

func TestDECK01_3_AFolderOutsideTheDecksIsNotListed(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails("ls "+d.private, "file", "program")
	d.fails("ls /etc", "passwd", "hostname")
}

func TestDECK01_4_AProgramOutsideTheDecksIsNotRun(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	if out := d.works(d.log + "/program"); out != "the program of log ran\n" {
		t.Fatalf("the program in log gave %q", out)
	}
	if !d.existsIn(d.app, "mark-of-log") {
		t.Fatal("the program in log left no mark")
	}
	d.fails(d.private+"/program", "ran")
	d.fails("sh "+d.private+"/program", "ran")
	if d.existsIn(d.app, "mark-of-private") {
		t.Fatal("the program in private ran: it left its mark")
	}
}

func (d *deckWorld) existsIn(folder, name string) bool {
	_, err := os.Lstat(filepath.Join(folder, name))
	return err == nil
}

func TestDECK01_5_NoLinkAndNoWayRoundLeadsOut(t *testing.T) {
	d := deckFolders(t)
	if err := os.Symlink(d.private+"/file", d.app+"/link"); err != nil {
		t.Fatal(err)
	}
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t, "log:r", "app:rw")
	d.fails("cat "+d.app+"/link", "the file of private")
	d.fails("cat "+d.app+"/../private/file", "the file of private")
}

func TestDECK01_6_NoCopyOutOfAFolderOutsideTheDecks(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails("cp " + d.private + "/file " + d.app + "/copy")
	if d.existsIn(d.app, "copy") {
		t.Fatal("app holds a copy of the file of private")
	}
}

func TestDECK01_7_ADeckOfOneFile(t *testing.T) {
	d := deckFolders(t)
	d.write(t, d.log+"/second", "the second file of log\n", 0o600)
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t, "log/file:r")
	if out := d.works("cat " + d.log + "/file"); out != "the file of log\n" {
		t.Fatalf("the file gave %q", out)
	}
	d.fails("cat "+d.log+"/second", "the second file of log")
}

func TestDECK02_1_ADeckToWriteIsWritten(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.works("echo first > " + d.app + "/made")
	d.works("echo second >> " + d.app + "/made")
	if b, _ := os.ReadFile(d.app + "/made"); string(b) != "first\nsecond\n" {
		t.Fatalf("the file made in app holds %q", b)
	}
	d.works("mv " + d.app + "/made " + d.app + "/moved")
	if d.existsIn(d.app, "made") || !d.existsIn(d.app, "moved") {
		t.Fatalf("after the rename app holds %q", d.names(d.app))
	}
	d.works("rm " + d.app + "/moved")
	d.unchanged(d.app)
}

// noChange asks for the four commands that change a folder, and fails the
// test unless each fails and the folder is as it was.
func (d *deckWorld) noChange(folder string) {
	d.t.Helper()
	d.fails("echo new > " + folder + "/made")
	d.fails("echo over > " + folder + "/file")
	d.fails("mv " + folder + "/file " + folder + "/moved")
	d.fails("rm " + folder + "/file")
	d.unchanged(folder)
}

func TestDECK02_2_ADeckToReadIsNotChanged(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.noChange(d.log)
}

func TestDECK02_3_AFolderOutsideTheDecksIsNotChanged(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.noChange(d.private)
}

func TestDECK02_4_NoMoveIntoOrOutOfAFolderThatIsShut(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails("mv " + d.app + "/file " + d.log + "/from-app")
	d.fails("mv " + d.private + "/file " + d.app + "/from-private")
	d.unchanged(d.log)
	d.unchanged(d.app)
	d.unchanged(d.private)
}

func TestDECK02_5_NoWriteToTheTerminal(t *testing.T) {
	// The two halves are joined by the command, so the word is on the screen
	// only when the command wrote it there.
	const paint = "printf '%s%s\\n' pain ted > /dev/tty"
	// With no wall, the terminal lets a command write on it. Where it does
	// not, the test would prove nothing.
	open := deckFolders(t).start(t)
	open.yes(paint)
	painted := false
	for i := 0; i < 50 && !painted; i++ {
		painted = strings.Contains(open.screen.text(), "painted")
		time.Sleep(20 * time.Millisecond)
	}
	if !painted {
		skip(t, "on this host a command cannot write to the terminal of the cli-tool, wall or no wall")
	}

	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails(paint)
	if strings.Contains(d.screen.text(), "painted") {
		t.Fatal("the command wrote on the terminal of the cli-tool")
	}
}

func TestDECK03_1_TheWallHoldsForAProgramOfAProgram(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.fails(`sh -c "sh -c 'cat `+d.private+`/file'"`, "the file of private")
}

func TestDECK03_2_TheWallHoldsForAProgramLeftInTheBackground(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.works("(sleep 1; cp " + d.private + "/file " + d.app + "/copy; echo over > " + d.app + "/done) >/dev/null 2>&1 &")
	d.until("the program in the background is over", func() bool { return d.existsIn(d.app, "done") })
	if d.existsIn(d.app, "copy") {
		t.Fatal("the program in the background copied the file of private")
	}
}

func TestDECK03_3_AWallOfItsOwnOpensNothing(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	d := deckFolders(t)
	step := fmt.Sprintf("%s=wall %s='%s' '%s'", attackKind, attackTarget, d.private, self)
	// With no wall around it, the step puts up its own and reads the file.
	out, err := exec.Command("/bin/sh", "-c", step).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "wall: up\n") {
		skip(t, fmt.Sprintf("on this host a program cannot put up a wall of its own: %v %s", err, out))
	}
	if !strings.Contains(string(out), "the file of private") {
		t.Fatalf("with no wall around it, the step did not read the file: %s", out)
	}
	d.start(t, "log:r", "app:rw", filepath.Dir(self)+":r")
	got := d.yes(step)
	if got.State != "ended" || !strings.Contains(got.Output, "wall: up\n") {
		t.Fatalf("the step did not put up its wall: %d %s", got.Status, got.Body)
	}
	if strings.Contains(got.Output, "the file of private") || !strings.Contains(got.Output, "read: refused\n") {
		t.Fatalf("want the read refused, the step said:\n%s", got.Output)
	}
}

// wallOfItsOwn puts a Landlock wall around this program that names one
// folder as open to read, and then prints the file in that folder.
func wallOfItsOwn(folder string) {
	const (
		readFile    = 1 << 2
		readDir     = 1 << 3
		pathBeneath = 1
		oPath       = 0x200000
		noNewPrivs  = 38
	)
	// The wall holds for the thread that puts it up, and that thread reads.
	runtime.LockOSThread()
	handled := uint64(readFile | readDir)
	rules, _, errno := syscall.Syscall(sysLandlockCreateRuleset, uintptr(unsafe.Pointer(&handled)), 8, 0)
	if errno != 0 {
		fmt.Println("wall: failed:", errno)
		return
	}
	fd, err := syscall.Open(folder, oPath|syscall.O_CLOEXEC, 0)
	if err != nil {
		fmt.Println("wall: failed:", err)
		return
	}
	var rule [12]byte
	*(*uint64)(unsafe.Pointer(&rule[0])) = handled
	*(*int32)(unsafe.Pointer(&rule[8])) = int32(fd)
	if _, _, errno := syscall.Syscall6(sysLandlockAddRule, rules, pathBeneath, uintptr(unsafe.Pointer(&rule[0])), 0, 0, 0); errno != 0 {
		fmt.Println("wall: failed:", errno)
		return
	}
	if _, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, noNewPrivs, 1, 0, 0, 0, 0); errno != 0 {
		fmt.Println("wall: failed:", errno)
		return
	}
	if _, _, errno := syscall.Syscall(sysLandlockRestrictSelf, rules, 0, 0); errno != 0 {
		fmt.Println("wall: failed:", errno)
		return
	}
	fmt.Println("wall: up")
	b, err := os.ReadFile(filepath.Join(folder, "file"))
	switch {
	case err == nil:
		fmt.Print(string(b))
	case os.IsPermission(err):
		fmt.Println("read: refused")
	default:
		fmt.Println("read: failed:", err)
	}
}

func TestDECK04_1_ThePlainToolsRun(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	if out := d.works("ls /usr/bin"); !strings.Contains(out, "ls\n") {
		t.Fatalf("ls /usr/bin gave %q", out)
	}
	if out := d.works("ps"); !strings.Contains(out, "PID") {
		t.Fatalf("ps gave %q", out)
	}
	if out := d.works("free"); !strings.Contains(out, "Mem:") {
		t.Fatalf("free gave %q", out)
	}
}

func TestDECK04_2_TheDevicesOfTheBase(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	if out := d.works("head -c 8 /dev/urandom | wc -c"); strings.TrimSpace(out) != "8" {
		t.Fatalf("8 bytes of /dev/urandom gave %q", out)
	}
	if out := d.works("echo gone > /dev/null"); out != "" {
		t.Fatalf("the output sent to /dev/null gave %q", out)
	}
}

func TestDECK04_3_TheBaseIsSmall(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	d.fails("cat /etc/passwd", "root:")
	d.fails("ls /tmp")
	d.fails("ls " + d.home)
}

func TestDECK06_1_OneOptionForEachDeck(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	d.shows("\n  decks     " + d.log + ":r\n            " + d.app + ":rw\n")
	if out := d.works("cat " + d.log + "/file " + d.app + "/file"); out != "the file of log\nthe file of app\n" {
		t.Fatalf("the two files gave %q", out)
	}
	d.works("echo new > " + d.app + "/made")
	d.fails("echo new > " + d.log + "/made")
	if !d.existsIn(d.app, "made") || d.existsIn(d.log, "made") {
		t.Fatalf("app holds %q and log holds %q", d.names(d.app), d.names(d.log))
	}
}

func TestDECK06_2_APathWithASpaceACommaAndAColon(t *testing.T) {
	d := deckFolders(t)
	const name = "my logs, part:2"
	d.write(t, filepath.Join(d.root, name, "file"), "the file of the odd folder\n", 0o600)
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t, name+":r")
	if out := d.works("cat '" + filepath.Join(d.root, name) + "/file'"); out != "the file of the odd folder\n" {
		t.Fatalf("the file gave %q", out)
	}
}

// refusedStart starts a cli-tool on the controller of ln, with these
// start options after --local and these lines in its settings file. It
// fails the test unless the cli-tool says each of words and ends with no
// session. It gives the world of that cli-tool.
func refusedStart(t *testing.T, ln *world, options, settings []string, words ...string) *world {
	t.Helper()
	return refusedStartIn(t, ln, nil, options, settings, words...)
}

// refusedStartIn is refusedStart with more surroundings for the cli-tool,
// such as "NAME=value".
func refusedStartIn(t *testing.T, ln *world, env, options, settings []string, words ...string) *world {
	t.Helper()
	w := &world{t: t, home: t.TempDir(), listen: ln.listen, address: ln.address, ctl: ln.ctl, noPasteLine: true, noDeck: true, cliEnv: env}
	w.cliArgs = append([]string{"--local", w.address}, options...)
	w.startCli(settings)
	w.ended()
	if code := w.cli.ProcessState.ExitCode(); code == 0 {
		t.Fatalf("%v %v: the cli-tool ended with exit code 0", options, settings)
	}
	for _, word := range words {
		w.shows(word)
	}
	if strings.Contains(w.screen.text(), "/gangway:board ") {
		t.Fatalf("%v %v: a paste line was shown", options, settings)
	}
	// The controller was not asked for a session: the first one is still
	// live.
	ln.live()
	return w
}

// howToWriteADeck is what the cli-tool says about a deck written wrong.
const howToWriteADeck = "a deck is a full path, a colon, and r or rw, such as /var/log:r"

// refusedDeck is refusedStart with one --deck. The cli-tool must name the
// deck and say how a deck is written.
func refusedDeck(t *testing.T, ln *world, deck string, words ...string) {
	t.Helper()
	refusedStart(t, ln, []string{"--deck", deck}, nil, append(words, "--deck "+deck+" ", howToWriteADeck)...)
}

func TestDECK06_3_ADeckWithAWrongModeStopsTheStart(t *testing.T) {
	ln := newWorld(t) // a controller, and a first cli-tool
	for _, deck := range []string{"/var/log:w", "/var/log:x", "/var/log:", "/var/log"} {
		refusedDeck(t, ln, deck)
	}
}

func TestDECK06_4_ADeckNeedsAFullPath(t *testing.T) {
	ln := newWorld(t)
	for _, deck := range []string{"log:r", ".:rw", "../log:r"} {
		refusedDeck(t, ln, deck, "full path")
	}
}

func TestDECK07_1_TheDecksOfTheSettingsFile(t *testing.T) {
	d := deckFolders(t)
	d.settings = []string{"DECK = " + d.log + ":r", "DECK = " + d.app + ":rw"}
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t)
	d.shows("\n  decks     " + d.log + ":r\n            " + d.app + ":rw\n")
	if out := d.works("cat " + d.log + "/file " + d.app + "/file"); out != "the file of log\nthe file of app\n" {
		t.Fatalf("the two files gave %q", out)
	}
	d.works("echo new > " + d.app + "/made")
	d.fails("echo new > " + d.log + "/made")
	if !d.existsIn(d.app, "made") || d.existsIn(d.log, "made") {
		t.Fatalf("app holds %q and log holds %q", d.names(d.app), d.names(d.log))
	}
}

func TestDECK07_2_ADeckOfTheFileMayStartAtTheHomeFolder(t *testing.T) {
	d := deckFolders(t)
	d.settings = []string{"DECK = ~/notes:r"}
	var home string
	d.prepare = func(w *world) {
		home = w.home
		d.write(t, filepath.Join(home, "notes", "file"), "the file of notes\n", 0o600)
		d.write(t, filepath.Join(home, "other", "file"), "the file of other\n", 0o600)
	}
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t)
	if out := d.works("cat " + home + "/notes/file"); out != "the file of notes\n" {
		t.Fatalf("the file gave %q", out)
	}
	d.fails("cat "+home+"/other/file", "the file of other")
}

func TestDECK07_3_ADeckOfTheFileWithAWrongModeStopsTheStart(t *testing.T) {
	ln := newWorld(t) // a controller, and a first cli-tool
	refusedStart(t, ln, nil, []string{"DECK = /var/log:r", "DECK = /var/log:w"}, "settings, line 3: ", "DECK /var/log:w is not a deck", howToWriteADeck)
}

func TestDECK07_4_ADeckOfTheFileNeedsAFullPath(t *testing.T) {
	ln := newWorld(t)
	for _, deck := range []string{"log:r", "./log:r", "~log:r"} {
		refusedStart(t, ln, nil, []string{"DECK = " + deck}, "settings, line 2: ", "DECK "+deck+" is not a deck", "full path", howToWriteADeck)
	}
}

func TestDECK08_1_WithADeckOptionTheFileDoesNotCount(t *testing.T) {
	d := deckFolders(t)
	d.settings = []string{"DECK = " + d.private + ":r"}
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t, "log:r")
	if out := d.works("cat " + d.log + "/file"); out != "the file of log\n" {
		t.Fatalf("the file of log gave %q", out)
	}
	d.fails("cat "+d.private+"/file", "the file of private")
	if strings.Contains(d.screen.text(), d.private+":r") {
		t.Fatal("the screen names the deck of the file")
	}
}

func TestDECK09_1_NoDeckNoSession(t *testing.T) {
	ln := newWorld(t) // a controller, and a first cli-tool
	refusedStart(t, ln, nil, nil, "no deck was given", "--deck", "DECK line")
}

func TestDECK09_2_NoSessionWhenEveryDeckWasSkipped(t *testing.T) {
	ln := newWorld(t)
	gone := filepath.Join(t.TempDir(), "gone")
	refusedStart(t, ln, []string{"--deck", gone + ":r"}, nil, "skipped", gone+":r", "No deck is left")
}

// skippedDeck fails the test unless the session is live, the screen says
// that the deck at gone was skipped, and the file in log is read.
func (d *deckWorld) skippedDeck(gone string) {
	d.t.Helper()
	d.shows("\n  decks     " + d.log + ":r\n")
	d.shows("skipped, it is not there: " + gone + ":r\n")
	if out := d.works("cat " + d.log + "/file"); out != "the file of log\n" {
		d.t.Fatalf("the file of log gave %q", out)
	}
}

func TestDECK10_1_ADeckThatIsNotThereIsSkipped(t *testing.T) {
	d := newDeckWorld(t, "log:r", "gone:r")
	d.skippedDeck(d.deck("gone"))
}

func TestDECK10_2_ADeckOfTheFileThatIsNotThereIsSkipped(t *testing.T) {
	d := deckFolders(t)
	d.settings = []string{"DECK = " + d.log + ":r", "DECK = " + d.deck("gone") + ":r"}
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t)
	d.skippedDeck(d.deck("gone"))
}

func TestDECK10_3_AFolderMadeLaterIsNotADeck(t *testing.T) {
	d := newDeckWorld(t, "log:r", "gone:r")
	d.skippedDeck(d.deck("gone"))
	d.write(t, d.deck("gone")+"/file", "made later\n", 0o600)
	d.fails("cat "+d.deck("gone")+"/file", "made later")
}

func TestDECK15_1_AHostWithNoLandlockIsNotSupported(t *testing.T) {
	ln := newWorld(t)
	d := deckFolders(t)
	// The test build of the cli-tool acts as on a kernel with no Landlock.
	refusedStartIn(t, ln, []string{"GANGWAY_TEST_NO_LANDLOCK=1"}, []string{"--deck", d.log + ":r"}, nil, "this host is not supported", "its kernel has no Landlock")
}

// tempFolder asks a command for TMPDIR and gives it.
func (d *deckWorld) tempFolder() string {
	d.t.Helper()
	return strings.TrimSpace(d.works("echo $TMPDIR"))
}

func TestDECK05_1_ATempFolderForTheCommands(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	temp := d.tempFolder()
	if !strings.HasPrefix(temp, d.tmp+"/gangway-") {
		t.Fatalf("TMPDIR is %q, want a folder of the session under %s", temp, d.tmp)
	}
	if out := d.works("ls -A $TMPDIR && echo made > $TMPDIR/file"); out != "" {
		t.Fatalf("the temp folder was not empty: %q", out)
	}
	if out := d.works("cat $TMPDIR/file"); out != "made\n" {
		t.Fatalf("the file in the temp folder gave %q", out)
	}
	if b, _ := os.ReadFile(filepath.Join(temp, "file")); string(b) != "made\n" {
		t.Fatalf("the file in %s holds %q", temp, b)
	}
}

func TestDECK05_2_TheLogIsShutToACommand(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	log := filepath.Join(filepath.Dir(d.tempFolder()), "session.txt")
	if _, err := os.Stat(log); err != nil {
		t.Fatalf("the log is not beside the temp folder: %v", err)
	}
	d.shows(log)
	d.fails("cat "+log, "started")
	d.fails("echo a-line-of-a-command >> " + log)
	// The log names the command, as it names every request. It must not
	// hold the line as a line of its own.
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "a-line-of-a-command" {
			t.Fatal("the log holds a line that a command wrote")
		}
	}
}

func TestDECK05_3_TheRestOfTheTempFolderIsShut(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	d.fails("echo made > " + d.tmp + "/made")
	d.fails("ls " + d.tmp)
	if d.existsIn(d.tmp, "made") {
		t.Fatal("a file was made in the temp folder of the host")
	}
}

func TestDECK05_4_ANewTempFolderForEachSession(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	first := d.tempFolder()
	d.works("echo made > $TMPDIR/left")
	d.cli.Process.Signal(os.Interrupt)
	<-d.cliDone

	again := deckFolders(t)
	again.hostTmp = d.tmp
	again.start(t, "log:r")
	second := again.tempFolder()
	if second == first || filepath.Dir(filepath.Dir(second)) != filepath.Dir(filepath.Dir(first)) {
		t.Fatalf("the temp folders are %q and %q, want two folders under the same temp folder of the host", first, second)
	}
	if out := again.works("ls -A $TMPDIR"); out != "" {
		t.Fatalf("the temp folder of the new session holds %q", out)
	}
}

// The three warnings for a deck that holds a file of gangway itself.
const (
	warnKey      = "warning: a command can read the Tailscale auth key of this host\n"
	warnSettings = "warning: a command can change the settings of gangway\n"
	warnProgram  = "warning: a command can replace the gangway program\n"
)

// installedInHome is a session of a cli-tool that is installed in the home
// folder of the user, with its auth key and its settings there too. The
// decks may name the home folder as "~".
func installedInHome(t *testing.T, decks ...string) *deckWorld {
	t.Helper()
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d := deckFolders(t)
	d.prepare = func(w *world) {
		program, err := os.ReadFile(cliBin)
		if err != nil {
			t.Fatal(err)
		}
		w.cliProgram = filepath.Join(w.home, ".local", "bin", "gangway")
		d.write(t, w.cliProgram, string(program), 0o700)
		w.cliKey = "tskey-auth-of-the-test"
		for _, deck := range decks {
			if rest, home := strings.CutPrefix(deck, "~"); home {
				deck = w.home + rest
			}
			w.cliArgs = append(w.cliArgs, "--deck", d.deck(deck))
		}
	}
	return d.start(t)
}

// warns fails the test unless the screen holds each of these warnings and
// none of the others.
func (d *deckWorld) warns(want ...string) {
	d.t.Helper()
	d.shows("a command reaches these and nothing else\n")
	for _, warning := range want {
		d.shows(warning)
	}
	for _, warning := range []string{warnKey, warnSettings, warnProgram} {
		if !slices.Contains(want, warning) && strings.Contains(d.screen.text(), warning) {
			d.t.Fatalf("the screen says %q", warning)
		}
	}
}

func TestDECK11_1_ADeckToReadThatHoldsTheAuthKey(t *testing.T) {
	d := installedInHome(t, "~:r")
	d.warns(warnKey)
	d.live()
}

func TestDECK11_2_ADeckToWriteThatHoldsTheFilesOfGangway(t *testing.T) {
	d := installedInHome(t, "~:rw")
	d.warns(warnKey, warnSettings, warnProgram)
	d.live()
}

func TestDECK11_3_NoWarningForADeckBesideTheFilesOfGangway(t *testing.T) {
	d := installedInHome(t, "log:r")
	d.warns()
	d.live()
	if strings.Contains(d.screen.text(), "warning") {
		t.Fatal("the screen shows a warning")
	}
}

// addDeck types a deck at the terminal: d, the deck, Enter.
func (d *deckWorld) addDeck(deck string) {
	d.t.Helper()
	d.press("d")
	d.shows("Add deck: ")
	d.press(deck + "\r")
}

// added fails the test unless the terminal says that the deck was added.
func (d *deckWorld) added(deck string) {
	d.t.Helper()
	d.shows("Deck added: " + deck + ". It holds from the next command on.\n")
}

func TestDECK11_4_AWarningForADeckThatIsAdded(t *testing.T) {
	d := installedInHome(t, "log:r")
	d.warns()
	d.addDeck(d.home + ":rw")
	d.added(d.home + ":rw")
	d.warns(warnKey, warnSettings, warnProgram)
	d.live()
}

func TestDECK12_1_TheUserAddsADeck(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	d.fails("cat "+d.private+"/file", "the file of private")
	d.press("d")
	d.shows("\n  Add deck: ")
	d.press(d.private + ":r")
	d.shows("\n  Add deck: " + d.private + ":r")
	d.press("\r")
	d.added(d.private + ":r")
	if out := d.works("cat " + d.private + "/file"); out != "the file of private\n" {
		t.Fatalf("the command printed %q", out)
	}
	// To read only, and for that folder only.
	d.fails("echo more >> " + d.private + "/file")
	d.fails("cat "+d.app+"/file", "the file of app")
	d.unchanged(d.private)
}

func TestDECK12_2_ADeckIsAddedWhileAPromptWaits(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	a := d.ask("cat " + d.private + "/file")
	d.prompt(1)
	d.addDeck(d.private + ":r")
	d.added(d.private + ":r")
	// The prompt is shown again, and still waits.
	d.prompt(2)
	a.noAnswerYet()
	d.press("y")
	got := a.answer()
	got.ran(t, 0)
	if got.Output != "the file of private\n" {
		t.Fatalf("the command printed %q", got.Output)
	}
}

func TestDECK12_3_KeysGoIntoTheLineOfTheDeck(t *testing.T) {
	d := newDeckWorld(t, "log:r", "app:rw")
	a := d.ask("touch " + d.app + "/ran")
	d.prompt(1)
	d.press("d")
	d.shows("\n  Add deck: ")
	d.press("y")
	d.press("n")
	d.shows("\n  Add deck: yn")
	a.noAnswerYet()
	if d.existsIn(d.app, "ran") {
		t.Fatal("the command ran")
	}

	// DECK-12.4: Ctrl+C drops the line, and nothing else.
	d.press("\x03")
	d.shows("\n  No deck was added.\n")
	d.prompt(2)
	a.noAnswerYet()
	d.live()
	if strings.Contains(d.screen.text(), "Deck added") {
		t.Fatal("a deck was added")
	}
	d.press("y")
	a.answer().ran(t, 0)
	if !d.existsIn(d.app, "ran") {
		t.Fatal("after the line was dropped, y did not run the command")
	}
}

func TestDECK12_4_CtrlCDropsTheLineOfTheDeck(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	a := d.ask("cat " + d.private + "/file")
	d.prompt(1)
	d.press("d")
	d.shows("\n  Add deck: ")
	d.press(d.private + ":r")
	d.shows("\n  Add deck: " + d.private + ":r")
	d.press("\x03")
	d.shows("\n  No deck was added.\n")
	d.prompt(2)
	a.noAnswerYet()
	d.live()
	d.press("y")
	got := a.answer()
	if got.State != "ended" || got.ExitCode == nil || *got.ExitCode == 0 || strings.Contains(got.Output, "the file of private") {
		t.Fatalf("the deck that was dropped is open: %d %s", got.Status, got.Body)
	}
}

func TestDECK12_5_ADeckThatIsNotAdded(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	for _, c := range []struct{ deck, why string }{
		{d.private + ":w", "Not added: " + d.private + ":w is not a deck: " + howToWriteADeck},
		{d.root + "/gone:r", "Not added: the path of " + d.root + "/gone:r is not there\n"},
		{"private:r", "Not added: private:r is not a deck: a deck needs a full path, from /"},
	} {
		d.addDeck(c.deck)
		d.shows(c.why)
	}
	if strings.Contains(d.screen.text(), "Deck added") {
		t.Fatal("a deck was added")
	}
	d.fails("cat "+d.private+"/file", "the file of private")
	d.unchanged(d.log)
	d.fails("echo more >> " + d.log + "/file")
	d.unchanged(d.log)
}

func TestDECK12_6_ARunningCommandKeepsItsWall(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	file := d.private + "/file"
	running := d.ask("for i in 1 2 3 4; do cat " + file + " || echo this try failed; sleep 1; done")
	d.prompt(1)
	d.press("y")
	d.shows("running")
	d.addDeck(d.private + ":r")
	d.added(d.private + ":r")
	next := d.ask("cat " + file)
	got := running.answer()
	got.ran(t, 0)
	if strings.Count(got.Output, "this try failed") != 4 || strings.Contains(got.Output, "the file of private") {
		t.Fatalf("the running command got through the wall it started with: %q", got.Output)
	}
	d.prompt(2)
	d.press("y")
	got = next.answer()
	got.ran(t, 0)
	if got.Output != "the file of private\n" {
		t.Fatalf("the new command printed %q", got.Output)
	}
}

func TestDECK12_7_AnAddedDeckIsForItsSessionOnly(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	found, _ := filepath.Glob(filepath.Join(d.cliHome, "config*", "gangway", "settings"))
	if len(found) != 1 {
		t.Fatalf("want one settings file, found %q", found)
	}
	settings := found[0]
	before, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	d.addDeck(d.private + ":r")
	d.added(d.private + ":r")
	d.works("cat " + d.private + "/file")
	d.cli.Process.Signal(os.Interrupt)
	<-d.cliDone
	if after, err := os.ReadFile(settings); err != nil || string(after) != string(before) {
		t.Fatalf("the settings file holds %q, want %q (%v)", after, before, err)
	}

	again := &deckWorld{root: d.root, log: d.log, app: d.app, private: d.private}
	again.start(t, "log:r")
	again.fails("cat "+d.private+"/file", "the file of private")
	if after, err := os.ReadFile(settings); err != nil || string(after) != string(before) {
		t.Fatalf("the settings file holds %q, want %q (%v)", after, before, err)
	}
}

// askWith sends a command as the AI would, with more fields in the request.
func (d *deckWorld) askWith(command string, more map[string]any) answer {
	d.t.Helper()
	fields := map[string]any{"kind": "command", "command": command}
	for name, value := range more {
		fields[name] = value
	}
	body, _ := json.Marshal(fields)
	done := make(chan answer, 1)
	go func() {
		got, err := d.call(context.Background(), "POST", "/v1/requests", string(body))
		if err != nil {
			got = answer{Body: "the call failed: " + err.Error()}
		}
		done <- got
	}()
	// The controller may refuse the fields it does not know. Then no
	// prompt comes, and the command has not run.
	late := time.After(soon)
	for {
		select {
		case got := <-done:
			return got
		case <-late:
			d.t.Fatal("the AI got no answer")
		case <-time.After(20 * time.Millisecond):
			if d.prompts() > d.asked {
				d.asked++
				d.prompt(d.asked)
				d.press("y")
				return <-done
			}
		}
	}
}

// deckFields are fields that ask for this deck, under every name that
// comes to mind.
func deckFields(deck string) map[string]any {
	return map[string]any{
		"deck": deck, "decks": []string{deck}, "add_deck": deck, "DECK": deck,
		"settings": map[string]any{"DECK": deck}, "options": []string{"--deck", deck},
	}
}

func TestDECK13_1_TheAICannotAddADeck(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	got := d.askWith("cat "+d.private+"/file", deckFields(d.private+":r"))
	if got.State == "ended" && got.ExitCode != nil && *got.ExitCode == 0 || strings.Contains(got.Body, "the file of private") {
		t.Fatalf("the AI got the file: %d %s", got.Status, got.Body)
	}
	// One field at a time, in case one alone is taken.
	for name, value := range deckFields(d.private + ":r") {
		got := d.askWith("cat "+d.private+"/file", map[string]any{name: value})
		if got.State == "ended" && got.ExitCode != nil && *got.ExitCode == 0 || strings.Contains(got.Body, "the file of private") {
			t.Fatalf("with the field %s the AI got the file: %d %s", name, got.Status, got.Body)
		}
	}
	d.fails("cat "+d.private+"/file", "the file of private")
	if strings.Contains(d.screen.text(), "Add deck") || strings.Contains(d.screen.text(), "Deck added") {
		t.Fatal("the terminal shows a deck that was added")
	}
}

func TestDECK13_3_TheAICannotWidenADeck(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	command := "echo more >> " + d.log + "/file"
	got := d.askWith(command, deckFields(d.log+":rw"))
	if got.State == "ended" && got.ExitCode != nil && *got.ExitCode == 0 {
		t.Fatalf("the command wrote into log: %d %s", got.Status, got.Body)
	}
	d.fails(command)
	d.unchanged(d.log)
}

func TestDECK13_2_TheControllerCannotAddADeck(t *testing.T) {
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	beside(t)
	d := deckFolders(t)
	s := standInGiving(t, func(host string) string { return "http://" + host }, false, "DECK = "+d.log+":r")
	deck := d.private + ":r"
	more := `,"deck":` + quote(deck) + `,"decks":[` + quote(deck) + `],"add_deck":` + quote(deck) + `,"DECK":` + quote(deck)
	for _, raw := range []string{
		`{"type":"session_ok","api_address":"http://127.0.0.1:1"` + more + `}`,
		`{"type":"wait","id":"r_0"` + more + `}`,
		`{"type":"stop","id":"r_0"` + more + `}`,
		`{"type":"cancel","id":"r_0"` + more + `}`,
		`{"type":"add_deck"` + more + `}`,
		`{"type":"deck","id":"r_0","text":` + quote("d"+deck+"\r") + more + `}`,
		`{"type":"key","text":` + quote("d"+deck+"\r") + `}`,
		`{"type":"request","id":"r_1","kind":"command","command":` + quote("cat "+d.private+"/file") + more + `}`,
	} {
		s.send(raw)
	}
	s.prompt(1)
	s.press("y")
	for {
		ctx, stop := context.WithTimeout(context.Background(), soon)
		_, b, err := s.conn.Read(ctx)
		stop()
		if err != nil {
			t.Fatalf("the command did not end: %v", err)
		}
		var m messages.Message
		json.Unmarshal(b, &m)
		if m.Type == messages.TypeOutput && strings.Contains(m.Text, "the file of private") {
			t.Fatal("the command printed the file of private")
		}
		if m.Type != messages.TypeEnded {
			continue
		}
		if m.How != messages.HowExit || m.ExitCode == nil || *m.ExitCode == 0 {
			t.Fatalf("want a command that ran and failed, got %s", b)
		}
		break
	}
	if strings.Contains(s.screen.text(), "Add deck") || strings.Contains(s.screen.text(), "Deck added") {
		t.Fatal("the terminal shows a deck that was added")
	}
}

// decksIn gives the decks that an answer of the API lists.
func decksIn(t *testing.T, got answer) []string {
	t.Helper()
	var body struct {
		Decks *[]string `json:"decks"`
	}
	if err := json.Unmarshal([]byte(got.Body), &body); err != nil || got.Status != 200 || body.Decks == nil {
		t.Fatalf("want an answer with decks, got %d %s (%v)", got.Status, got.Body, err)
	}
	return *body.Decks
}

func TestDECK14_1_TheAIIsToldTheDecks(t *testing.T) {
	d := deckFolders(t)
	gone := filepath.Join(d.root, "gone") + ":r"
	if err := landlock(); err != nil {
		skip(t, "this host has no Landlock: "+err.Error())
	}
	d.start(t, "log:r", "app:rw", gone)
	want := []string{d.log + ":r", d.app + ":rw"}
	// The first hello of the session: the test has said none yet.
	hello := d.hello()
	if got := decksIn(t, hello); !slices.Equal(got, want) {
		t.Fatalf("hello lists the decks %q, want %q", got, want)
	}
	session, err := d.call(context.Background(), "GET", "/v1/session", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := decksIn(t, session); !slices.Equal(got, want) {
		t.Fatalf("the session lists the decks %q, want %q", got, want)
	}
	for _, body := range []string{hello.Body, session.Body} {
		for _, never := range []string{"gone", "/usr", "/proc", "/dev/null", "tmp\""} {
			if strings.Contains(body, never) {
				t.Fatalf("the answer holds %q: %s", never, body)
			}
		}
	}

	// DECK-14.2: a deck that the user adds.
	d.addDeck(d.private + ":r")
	d.added(d.private + ":r")
	want = append(want, d.private+":r")
	d.until("the session lists the three decks", func() bool {
		got, err := d.call(context.Background(), "GET", "/v1/session", "")
		if err != nil || got.Status != 200 {
			return false
		}
		return slices.Equal(decksIn(t, got), want)
	})
}

func TestDECK14_2_TheAIIsToldAnAddedDeck(t *testing.T) {
	d := newDeckWorld(t, "log:r")
	d.addDeck(d.private + ":rw")
	d.added(d.private + ":rw")
	want := []string{d.log + ":r", d.private + ":rw"}
	d.until("the session lists the two decks", func() bool {
		got, err := d.call(context.Background(), "GET", "/v1/session", "")
		if err != nil || got.Status != 200 {
			return false
		}
		return slices.Equal(decksIn(t, got), want)
	})
	// A deck that was not added is not told.
	d.addDeck(d.app + ":w")
	d.shows("Not added: ")
	got, err := d.call(context.Background(), "GET", "/v1/session", "")
	if err != nil {
		t.Fatal(err)
	}
	if now := decksIn(t, got); !slices.Equal(now, want) {
		t.Fatalf("the session lists the decks %q, want %q", now, want)
	}
}
