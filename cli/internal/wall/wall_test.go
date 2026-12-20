package wall

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kdop/gangway/shared/designcheck"
	"golang.org/x/sys/unix"
)

// nestTarget names a folder. With it set, the test program puts a wall of
// its own around a command, with that folder as its one deck, and the
// command prints the file in it.
const nestTarget = "GANGWAY_TEST_NEST"

// A command behind the wall is this test program, started with Word.
func TestMain(m *testing.M) {
	if target := os.Getenv(nestTarget); target != "" && (len(os.Args) < 2 || os.Args[1] != Word) {
		w, _ := Open([]Deck{{Path: target}})
		cmd := w.Command("/bin/sh", "cat "+target+"/file")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == Word {
		os.Exit(Behind(os.Args[2:]))
	}
	os.Exit(m.Run())
}

// host is three folders of a user, each with a file and a small program.
type host struct {
	t                 *testing.T
	log, app, private string
}

func newHost(t *testing.T) host {
	t.Helper()
	if err := Supported(); err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatalf("must not be skipped on GitHub: %v", err)
		}
		t.Skip(err)
	}
	dir := t.TempDir()
	h := host{t, filepath.Join(dir, "log"), filepath.Join(dir, "app"), filepath.Join(dir, "private")}
	for _, folder := range []string{h.log, h.app, h.private} {
		name := filepath.Base(folder)
		must(t, os.Mkdir(folder, 0o700))
		must(t, os.WriteFile(filepath.Join(folder, "file"), []byte("the file of "+name+"\n"), 0o600))
		must(t, os.WriteFile(filepath.Join(folder, "program"), []byte("#!/bin/sh\necho the program of "+name+" ran\n"), 0o700))
	}
	return h
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// wall is the wall with the decks log:r and app:rw.
func (h host) wall() *Wall {
	h.t.Helper()
	w, skipped := Open([]Deck{{Path: h.log}, {Path: h.app, Write: true}})
	if len(skipped) > 0 {
		h.t.Fatalf("skipped %v", skipped)
	}
	return w
}

// run runs a command behind the wall and gives its output and exit code.
func run(t *testing.T, w *Wall, command string) (string, int) {
	t.Helper()
	cmd := w.Command("/bin/sh", command)
	// The tools of the base only, whatever the machine of the test adds.
	cmd.Env = append(os.Environ(), "PATH=/usr/bin:/bin")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return string(out), 0
	case errors.As(err, &exit):
		return string(out), exit.ExitCode()
	}
	t.Fatalf("%s: %v", command, err)
	return "", 0
}

// works fails the test unless the command ends with exit code 0.
func works(t *testing.T, w *Wall, command string) string {
	t.Helper()
	out, code := run(t, w, command)
	if code != 0 {
		t.Fatalf("%s: exit code %d, want 0. Output: %s", command, code, out)
	}
	return out
}

// fails fails the test unless the command ends with another exit code than
// 0, and its output holds none of the words.
func fails(t *testing.T, w *Wall, command string, never ...string) {
	t.Helper()
	out, code := run(t, w, command)
	if code == 0 {
		t.Fatalf("%s: exit code 0, want a command that fails. Output: %s", command, out)
	}
	for _, word := range never {
		if strings.Contains(out, word) {
			t.Fatalf("%s: the output holds %q: %s", command, word, out)
		}
	}
}

// names gives the names in a folder.
func names(t *testing.T, folder string) string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	must(t, err)
	var all []string
	for _, e := range entries {
		all = append(all, e.Name())
	}
	return strings.Join(all, " ")
}

// UNIT-WALL-01. Requirement: DECK-06.
func TestUNITWALL01_ADeckIsRead(t *testing.T) {
	for text, want := range map[string]Deck{
		"/var/log:r":                {Path: "/var/log"},
		"/srv/app:rw":               {Path: "/srv/app", Write: true},
		"/:rw":                      {Path: "/", Write: true},
		"/var/log/:r":               {Path: "/var/log"},
		"/var//log/../log:r":        {Path: "/var/log"},
		"/srv/my app, v:2:r":        {Path: "/srv/my app, v:2"},
		"/srv/a:rw:r":               {Path: "/srv/a:rw"},
		"/home/kks/notes.txt:rw":    {Path: "/home/kks/notes.txt", Write: true},
		"/srv/\u03b1\u03b2\u03b3:r": {Path: "/srv/\u03b1\u03b2\u03b3"},
	} {
		got, err := Parse(text)
		if err != nil || got != want {
			t.Fatalf("%q gave %+v, %v, want %+v", text, got, err, want)
		}
	}
	for _, d := range []Deck{{Path: "/var/log"}, {Path: "/srv/a:b", Write: true}} {
		if again, err := Parse(d.String()); err != nil || again != d {
			t.Fatalf("%+v is written %q, which is read as %+v, %v", d, d.String(), again, err)
		}
	}
}

// UNIT-WALL-02. Requirement: DECK-06.
func TestUNITWALL02_ADeckThatIsWrittenWrong(t *testing.T) {
	for _, text := range []string{"/var/log:w", "/var/log:x", "/var/log:", "/var/log", "/var/log:R", "/var/log:rw ", "/var/log: r", ":r", ""} {
		if got, err := Parse(text); err == nil || !strings.Contains(err.Error(), HowToWrite) || got != (Deck{}) {
			t.Fatalf("%q gave %+v, %v, want an error that says how a deck is written", text, got, err)
		}
	}
	for _, text := range []string{"log:r", ".:rw", "./log:r", "../log:r", "~/log:r", "~:rw"} {
		if got, err := Parse(text); err == nil || !strings.Contains(err.Error(), "full path") || got != (Deck{}) {
			t.Fatalf("%q gave %+v, %v, want an error that asks for a full path", text, got, err)
		}
	}
}

// UNIT-WALL-03. Requirement: DECK-01.
func TestUNITWALL03_NoReadOutsideTheDecks(t *testing.T) {
	h := newHost(t)
	w := h.wall()
	if out := works(t, w, "cat "+h.log+"/file "+h.app+"/file"); out != "the file of log\nthe file of app\n" {
		t.Fatalf("the files in the decks gave %q", out)
	}
	if out := works(t, w, h.log+"/program"); out != "the program of log ran\n" {
		t.Fatalf("the program in the deck gave %q", out)
	}
	fails(t, w, "cat "+h.private+"/file", "the file of private")
	fails(t, w, "ls "+h.private, "file", "program")
	fails(t, w, "ls /etc", "passwd")
	fails(t, w, h.private+"/program", "ran")
	fails(t, w, "sh "+h.private+"/program", "ran")
	fails(t, w, "cp "+h.private+"/file "+h.app+"/copy")
	if got := names(t, h.app); got != "file program" {
		t.Fatalf("app holds %q after the copy", got)
	}

	// Neither a link nor a way round leads out of a deck.
	must(t, os.Symlink(h.private+"/file", h.app+"/link"))
	must(t, os.Symlink(h.private, h.app+"/folder"))
	fails(t, w, "cat "+h.app+"/link", "the file of private")
	fails(t, w, "cat "+h.app+"/folder/file", "the file of private")
	fails(t, w, "cat "+h.app+"/../private/file", "the file of private")
}

// UNIT-WALL-04. Requirement: DECK-02.
func TestUNITWALL04_NoChangeOutsideTheDecksToWrite(t *testing.T) {
	h := newHost(t)
	w := h.wall()
	works(t, w, "echo new > "+h.app+"/made")
	works(t, w, "echo more >> "+h.app+"/made")
	works(t, w, "mv "+h.app+"/made "+h.app+"/moved")
	if b, _ := os.ReadFile(h.app + "/moved"); string(b) != "new\nmore\n" {
		t.Fatalf("the file made in app holds %q", b)
	}
	works(t, w, "rm "+h.app+"/moved")
	works(t, w, "mkdir "+h.app+"/sub && rmdir "+h.app+"/sub")

	for _, folder := range []string{h.log, h.private} {
		name := filepath.Base(folder)
		for _, command := range []string{
			"echo new > " + folder + "/made",
			"mkdir " + folder + "/sub",
			"echo over > " + folder + "/file",
			"echo more >> " + folder + "/file",
			"truncate -s 0 " + folder + "/file",
			"mv " + folder + "/file " + folder + "/moved",
			"rm " + folder + "/file",
			"ln -s /etc " + folder + "/link",
			"mv " + h.app + "/file " + folder + "/from-app",
			"mv " + folder + "/file " + h.app + "/from-" + name,
			"ln " + folder + "/file " + h.app + "/hard",
		} {
			fails(t, w, command)
		}
		if got := names(t, folder); got != "file program" {
			t.Fatalf("%s holds %q", name, got)
		}
		if b, _ := os.ReadFile(folder + "/file"); string(b) != "the file of "+name+"\n" {
			t.Fatalf("the file of %s holds %q", name, b)
		}
	}
	if got := names(t, h.app); got != "file program" {
		t.Fatalf("app holds %q", got)
	}
}

// UNIT-WALL-05. Requirement: DECK-03.
func TestUNITWALL05_TheWallHoldsForAllThatACommandStarts(t *testing.T) {
	h := newHost(t)
	w := h.wall()
	fails(t, w, "sh -c 'sh -c \"cat "+h.private+"/file\"'", "the file of private")
	fails(t, w, "echo 'cat "+h.private+"/file' > "+h.app+"/step && sh "+h.app+"/step", "the file of private")

	// A program left in the background, at work after the command is over.
	cmd := w.Command("/bin/sh", "(sleep 0.3; cp "+h.private+"/file "+h.app+"/copy; touch "+h.app+"/done) >/dev/null 2>&1 &")
	cmd.Env = append(os.Environ(), "PATH=/usr/bin:/bin")
	must(t, cmd.Run())
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(h.app + "/done"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the program in the background did not get to its end")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := os.Stat(h.app + "/copy"); err == nil {
		t.Fatal("the program in the background copied the file of private")
	}

	// A command that puts a wall of its own around itself, one that names
	// private, opens nothing. With no wall around it, the same step reads
	// the file, so the try is a real one.
	self, err := os.Executable()
	must(t, err)
	tight, skipped := Open([]Deck{{Path: h.log}, {Path: filepath.Dir(self)}})
	if len(skipped) > 0 {
		t.Fatalf("skipped %v", skipped)
	}
	nest := exec.Command(self)
	nest.Env = append(os.Environ(), nestTarget+"="+h.private)
	if out, err := nest.CombinedOutput(); err != nil || string(out) != "the file of private\n" {
		t.Fatalf("with no wall around it, the step gave %q, %v", out, err)
	}
	nest = tight.Command("/bin/sh", self)
	nest.Env = append(os.Environ(), nestTarget+"="+h.private)
	out, err := nest.CombinedOutput()
	if err == nil || strings.Contains(string(out), "the file of private") {
		t.Fatalf("behind the wall, the step gave %q, %v, want a command that fails", out, err)
	}
}

// UNIT-WALL-06. Requirement: DECK-04.
func TestUNITWALL06_TheBaseIsOpenWithNoDeck(t *testing.T) {
	h := newHost(t)
	w, _ := Open(nil)
	if out := works(t, w, "ls /usr/bin"); !strings.Contains(out, "ls") {
		t.Fatalf("ls /usr/bin gave %q", out)
	}
	if out := works(t, w, "head -c 8 /dev/urandom | wc -c"); strings.TrimSpace(out) != "8" {
		t.Fatalf("8 bytes of /dev/urandom gave %q", out)
	}
	if out := works(t, w, "head -c 8 /dev/zero | wc -c"); strings.TrimSpace(out) != "8" {
		t.Fatalf("8 bytes of /dev/zero gave %q", out)
	}
	works(t, w, "echo gone > /dev/null")
	if out := works(t, w, "cat /proc/self/status"); !strings.Contains(out, "Pid:") {
		t.Fatalf("/proc/self/status gave %q", out)
	}
	fails(t, w, "ls /etc", "passwd")
	fails(t, w, "ls "+os.TempDir())
	fails(t, w, "cat "+h.log+"/file", "the file of log")
	fails(t, w, "echo x > "+h.app+"/made")
	fails(t, w, "echo x > /dev/urandom")
	if _, err := os.Stat(h.app + "/made"); err == nil {
		t.Fatal("a file was made with no deck")
	}
}

// UNIT-WALL-07. Requirement: DECK-01.
func TestUNITWALL07_ADeckOfOneFile(t *testing.T) {
	h := newHost(t)
	w, skipped := Open([]Deck{{Path: h.log + "/file"}, {Path: h.app + "/file", Write: true}})
	if len(skipped) > 0 {
		t.Fatalf("skipped %v", skipped)
	}
	if out := works(t, w, "cat "+h.log+"/file"); out != "the file of log\n" {
		t.Fatalf("the file gave %q", out)
	}
	fails(t, w, "cat "+h.log+"/program", "echo")
	fails(t, w, "ls "+h.log, "program")
	fails(t, w, "echo over > "+h.log+"/file")
	works(t, w, "echo over > "+h.app+"/file")
	fails(t, w, "echo new > "+h.app+"/made")
	fails(t, w, "rm "+h.app+"/file")
	if b, _ := os.ReadFile(h.app + "/file"); string(b) != "over\n" {
		t.Fatalf("the file of app holds %q", b)
	}
}

// UNIT-WALL-08. Requirement: DECK-10.
func TestUNITWALL08_ADeckIsTiedToWhatIsThereAtTheStart(t *testing.T) {
	h := newHost(t)
	gone := filepath.Join(filepath.Dir(h.log), "gone")
	w, skipped := Open([]Deck{{Path: h.log}, {Path: gone}, {Path: gone + "/deeper", Write: true}})
	if len(skipped) != 2 || skipped[0].Path != gone || skipped[1].Path != gone+"/deeper" {
		t.Fatalf("skipped %v, want the two decks that are not there", skipped)
	}
	// A folder made later in the place of a skipped deck is not open.
	must(t, os.Mkdir(gone, 0o700))
	must(t, os.WriteFile(gone+"/file", []byte("made later\n"), 0o600))
	fails(t, w, "cat "+gone+"/file", "made later")
	works(t, w, "cat "+h.log+"/file")

	// Another folder put in the place of a deck is not open either. The deck
	// is still the folder that was there.
	must(t, os.Rename(h.log, h.log+"-moved"))
	must(t, os.Symlink(h.private, h.log))
	fails(t, w, "cat "+h.log+"/file", "the file of private")
	if out := works(t, w, "cat "+h.log+"-moved/file"); out != "the file of log\n" {
		t.Fatalf("the moved deck gave %q", out)
	}
}

// UNIT-WALL-09. Requirement: DECK-01.
func TestUNITWALL09_TheCommandGetsNoOpenFolder(t *testing.T) {
	h := newHost(t)
	w := h.wall()
	// The same as with no wall: what the test itself was started with, and
	// the folder that ls reads.
	plain := exec.Command("/bin/sh", "-c", "ls /proc/self/fd")
	plain.Env = append(os.Environ(), "PATH=/usr/bin:/bin")
	want, err := plain.CombinedOutput()
	must(t, err)
	if out := works(t, w, "ls /proc/self/fd"); out != string(want) {
		t.Fatalf("the open files of a command are %q, and with no wall %q", out, want)
	}
}

// UNIT-WALL-10. Requirement: DECK-15.
func TestUNITWALL10_AHostThatCannotKeepTheWall(t *testing.T) {
	for _, err := range []error{unix.ENOSYS, unix.EOPNOTSUPP} {
		if got := supported(0, err); got == nil || !strings.Contains(got.Error(), "not supported") || !strings.Contains(got.Error(), "has no Landlock") {
			t.Fatalf("%v gave %v, want an error that says the kernel has no Landlock", err, got)
		}
	}
	for _, kind := range []int{1, 2} {
		if got := supported(kind, nil); got == nil || !strings.Contains(got.Error(), "not supported") || !strings.Contains(got.Error(), "too old") {
			t.Fatalf("Landlock %d gave %v, want an error that says it is too old", kind, got)
		}
	}
	for _, kind := range []int{3, 4, 5, 9} {
		if got := supported(kind, nil); got != nil {
			t.Fatalf("Landlock %d gave %v, want no error", kind, got)
		}
	}
	if got := supported(0, unix.EPERM); got == nil || !strings.Contains(got.Error(), "not supported") {
		t.Fatalf("an error of another kind gave %v", got)
	}
}

// UNIT-WALL-11. Requirement: DECK-01.
func TestUNITWALL11_NoWallNoCommand(t *testing.T) {
	h := newHost(t)
	mark := h.app + "/ran"
	self, err := os.Executable()
	must(t, err)
	for _, words := range [][]string{
		{},
		{"--"},
		{"r"},
		{"r", "--"},
		{"x", "--", "/bin/sh", "-c", "touch " + mark},
		// A mode with no open file behind it.
		{"rw", "rw", "rw", "rw", "--", "/bin/sh", "-c", "touch " + mark},
	} {
		cmd := exec.Command(self, append([]string{Word}, words...)...)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 126 || !strings.Contains(string(out), "cannot put up the wall") {
			t.Fatalf("%v gave %v and %q, want exit code 126 and the reason", words, err, out)
		}
		if _, err := os.Stat(mark); err == nil {
			t.Fatalf("%v: the command ran with no wall", words)
		}
	}
}

// UNIT-WALL-13. Requirement: DECK-05.
func TestUNITWALL13_ADeckAddedToAWall(t *testing.T) {
	h := newHost(t)
	w := h.wall()
	fails(t, w, "cat "+h.private+"/file", "the file of private")
	if w.Add(Deck{Path: filepath.Join(h.private, "gone"), Write: true}) {
		t.Fatal("a deck that is not there was added")
	}
	fails(t, w, "cat "+h.private+"/file", "the file of private")
	if !w.Add(Deck{Path: h.private, Write: true}) {
		t.Fatal("the deck was not added")
	}
	if out := works(t, w, "cat "+h.private+"/file"); out != "the file of private\n" {
		t.Fatalf("the file of the added deck gave %q", out)
	}
	works(t, w, "echo new > "+h.private+"/made")
	// The decks from before still hold as they were.
	works(t, w, "cat "+h.log+"/file")
	fails(t, w, "echo new > "+h.log+"/made")
}

// UNIT-WALL-12. Requirement: DECK-15.
func TestUNITWALL12_OnlyTheTestBuildCanActAsAHostWithNoLandlock(t *testing.T) {
	read := func(name string) string {
		code, err := os.ReadFile(name)
		must(t, err)
		return string(code)
	}
	every := read("landlock_real.go")
	if !strings.HasPrefix(every, "//go:build !gangwaytest\n") {
		t.Fatal("landlock_real.go is not the file of every build but the test build")
	}
	if strings.Contains(every, "import") || !strings.Contains(every, "func noLandlock() bool { return false }") {
		t.Fatal("landlock_real.go must say no, as fixed text with no package")
	}
	if !strings.HasPrefix(read("landlock_test_build.go"), "//go:build gangwaytest\n") {
		t.Fatal("landlock_test_build.go can get into a build that is not for the tests")
	}
	for _, name := range []string{"wall_linux.go", "deck.go"} {
		if code := read(name); strings.Contains(code, "GANGWAY_TEST") {
			t.Fatalf("%s names a variable of the test build", name)
		}
	}
	if noLandlock() {
		t.Fatal("this build can act as a host with no Landlock")
	}
}

func TestDesignAndGoTestsMatch(t *testing.T) {
	designcheck.Match(t, "UNIT-WALL", "wall_test.go")
}
