package acceptance

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// deckWorld is a world whose user has three folders, log, app and
// private, each with a file and a small program. A program leaves a mark
// in app when it runs.
type deckWorld struct {
	*world
	root              string // the folder that holds the three
	log, app, private string
	asked             int // the prompts so far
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
	w := &world{t: t, home: t.TempDir(), listen: listen, address: "http://" + listen, ctl: new(*exec.Cmd), ownTerminal: true}
	// The tools of the base only, whatever the machine of the test adds.
	w.cliEnv = []string{"PATH=/usr/bin:/bin"}
	w.cliArgs = []string{"--local", w.address}
	for _, deck := range decks {
		w.cliArgs = append(w.cliArgs, "--deck", d.deck(deck))
	}
	w.startController()
	t.Cleanup(w.stopController)
	w.startCli(nil)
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

// refusedDeck starts a cli-tool with one --deck, and fails the test unless
// the cli-tool names the deck, says each of words, and ends with no
// session.
func refusedDeck(t *testing.T, ln *world, deck string, words ...string) {
	t.Helper()
	w := &world{t: t, home: t.TempDir(), listen: ln.listen, address: ln.address, ctl: ln.ctl, noPasteLine: true}
	w.cliArgs = []string{"--local", w.address, "--deck", deck}
	w.startCli(nil)
	w.ended()
	if code := w.cli.ProcessState.ExitCode(); code == 0 {
		t.Fatalf("--deck %s: the cli-tool ended with exit code 0", deck)
	}
	for _, word := range append(words, "--deck "+deck+" ", "a deck is a full path, a colon, and r or rw, such as /var/log:r") {
		w.shows(word)
	}
	if strings.Contains(w.screen.text(), "/gangway:board ") {
		t.Fatalf("--deck %s: a paste line was shown", deck)
	}
	// The controller was not asked for a session: the first one is still
	// live.
	ln.live()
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
