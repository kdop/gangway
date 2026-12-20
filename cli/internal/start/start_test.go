package start

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kdop/gangway/cli/internal/wall"
	"github.com/kdop/gangway/shared/designcheck"
)

// UNIT-START-01. Requirement: HOST-01.
func TestUNITSTART01_RootIsRefused(t *testing.T) {
	err := Check(0, true, true)
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("the error is %v, want one about root", err)
	}
}

// UNIT-START-02. Requirement: HOST-02.
func TestUNITSTART02_NoTerminalIsRefused(t *testing.T) {
	for _, c := range [][2]bool{{false, true}, {true, false}, {false, false}} {
		err := Check(1000, c[0], c[1])
		if err == nil || !strings.Contains(err.Error(), "terminal") {
			t.Fatalf("input %v, output %v: the error is %v, want one about a terminal", c[0], c[1], err)
		}
	}
}

// UNIT-START-03. Requirement: HOST-01, HOST-02.
func TestUNITSTART03_APlainUserAtATerminal(t *testing.T) {
	if err := Check(1000, true, true); err != nil {
		t.Fatal(err)
	}
}

// UNIT-START-04. Requirement: HOST-01.
func TestUNITSTART04_RootComesFirst(t *testing.T) {
	err := Check(0, false, false)
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("the error is %v, want the one about root", err)
	}
}

// UNIT-START-05. Requirement: HOST-04, HOST-08.
func TestUNITSTART05_TheWordsAfterTheName(t *testing.T) {
	for _, c := range []struct {
		args    []string
		what    int
		address string
	}{
		{nil, doSession, ""},
		{[]string{"login"}, doLogin, ""},
		{[]string{"--local"}, doLocal, ""},
		{[]string{"--local", "http://127.0.0.1:9000"}, doLocal, "http://127.0.0.1:9000"},
	} {
		got, err := Plan(c.args)
		if err != nil || !reflect.DeepEqual(got, Choice{What: c.what, Address: c.address}) {
			t.Fatalf("%v gave %+v, %v", c.args, got, err)
		}
	}
}

// UNIT-START-06. Requirement: HOST-04.
func TestUNITSTART06_WordsThatMakeNoSense(t *testing.T) {
	for _, args := range [][]string{
		{"start"}, {"login", "now"}, {"-local"}, {"--local", "a", "b"}, {"--help"}, {"Login"}, {""}, {"login", "--local"},
	} {
		_, err := Plan(args)
		if err == nil || !strings.Contains(err.Error(), "gangway login") || !strings.Contains(err.Error(), "gangway --local") {
			t.Fatalf("%v gave %v, want the text on how to start", args, err)
		}
	}
}

// UNIT-START-07. Requirement: LEN-02.
func TestUNITSTART07_TheLengthAskedForAtStart(t *testing.T) {
	for _, c := range []struct {
		args []string
		want Choice
	}{
		{[]string{"--length", "45m"}, Choice{What: doSession, Length: 45 * time.Minute}},
		{[]string{"--local", "--length", "90s"}, Choice{What: doLocal, Length: 90 * time.Second}},
		{[]string{"--length", "2h", "--local", "http://127.0.0.1:9000"}, Choice{What: doLocal, Address: "http://127.0.0.1:9000", Length: 2 * time.Hour}},
		{[]string{"--local", "http://127.0.0.1:9000", "--length", "10m"}, Choice{What: doLocal, Address: "http://127.0.0.1:9000", Length: 10 * time.Minute}},
	} {
		got, err := Plan(c.args)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%v gave %+v, %v, want %+v", c.args, got, err, c.want)
		}
	}
	for _, args := range [][]string{
		{"--length"}, {"--length", "0s"}, {"--length", "-5m"}, {"--length", "soon"}, {"--length", "30"},
		{"--length", "5m", "--length", "5m"}, {"login", "--length", "5m"}, {"--length", "5m", "login"},
		{"--local", "--length"}, {"--length", "--local"},
	} {
		got, err := Plan(args)
		if err == nil || !strings.Contains(err.Error(), "gangway login") || !strings.Contains(err.Error(), "--length") {
			t.Fatalf("%v gave %+v, %v, want the text on how to start", args, got, err)
		}
		if !reflect.DeepEqual(got, Choice{}) {
			t.Fatalf("%v gave %+v with its error", args, got)
		}
	}
}

// UNIT-START-08. Requirement: HOLD-03.
func TestUNITSTART08_ClosedToOtherProgramsBeforeAnythingElse(t *testing.T) {
	if closed, err := closedToOtherPrograms(); err != nil || closed {
		t.Fatalf("before the run: closed %v, %v, want a program that is still open", closed, err)
	}
	// The words make no sense, so the run stops at its first check.
	if code := Run([]string{"start"}, nil, nil, io.Discard); code != 2 {
		t.Fatalf("the run gave %d, want 2", code)
	}
	if closed, err := closedToOtherPrograms(); err != nil || !closed {
		t.Fatalf("after the run: closed %v, %v, want a program closed to other programs", closed, err)
	}
}

// UNIT-START-09. Requirement: HOLD-03.
func TestUNITSTART09_OnlyTheTestBuildCanBeLeftOpen(t *testing.T) {
	read := func(name string) string {
		code, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(code)
	}
	every := read("attach_open.go")
	if !strings.HasPrefix(every, "//go:build !gangwaytest\n") {
		t.Fatal("attach_open.go is not the file of every build but the test build")
	}
	if strings.Contains(every, "import") || !strings.Contains(every, "func leftOpen() bool { return false }") {
		t.Fatal("attach_open.go must say no, as fixed text with no package")
	}
	if !strings.HasPrefix(read("attach_open_test_build.go"), "//go:build gangwaytest\n") {
		t.Fatal("attach_open_test_build.go can get into a build that is not for the tests")
	}
	for _, name := range []string{"start.go", "attach_linux.go"} {
		if code := read(name); strings.Contains(code, "GANGWAY_TEST") {
			t.Fatalf("%s names a variable of the test build", name)
		}
	}
	if leftOpen() {
		t.Fatal("this build can be left open")
	}
}

// UNIT-START-10. Requirement: DECK-06.
func TestUNITSTART10_TheDecksAskedForAtStart(t *testing.T) {
	log, app := wall.Deck{Path: "/var/log"}, wall.Deck{Path: "/srv/my app, v:2", Write: true}
	for _, c := range []struct {
		args []string
		want Choice
	}{
		{[]string{"--deck", "/var/log:r"}, Choice{What: doSession, Decks: []wall.Deck{log}}},
		{[]string{"--deck", "/var/log:r", "--local", "--deck", "/srv/my app, v:2:rw"}, Choice{What: doLocal, Decks: []wall.Deck{log, app}}},
		{[]string{"--length", "5m", "--deck", "/var/log/:r"}, Choice{What: doSession, Length: 5 * time.Minute, Decks: []wall.Deck{log}}},
	} {
		got, err := Plan(c.args)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%v gave %+v, %v, want %+v", c.args, got, err, c.want)
		}
	}
	// A deck that is written wrong: the error names it and says how one is written.
	for _, deck := range []string{"/var/log:w", "/var/log:x", "/var/log:", "/var/log", "log:r", ".:rw", "../log:r", "~/log:r", ":r", ""} {
		got, err := Plan([]string{"--deck", deck})
		if err == nil || !strings.Contains(err.Error(), "--deck "+deck+" is not a deck") || !strings.Contains(err.Error(), wall.HowToWrite) {
			t.Fatalf("the deck %q gave %+v, %v, want an error that names it and says how a deck is written", deck, got, err)
		}
		if !reflect.DeepEqual(got, Choice{}) {
			t.Fatalf("the deck %q gave %+v with its error", deck, got)
		}
	}
	for _, deck := range []string{"log:r", ".:rw", "../log:r"} {
		if _, err := Plan([]string{"--deck", deck}); !strings.Contains(err.Error(), "full path") {
			t.Fatalf("the deck %q gave %v, want an error that asks for a full path", deck, err)
		}
	}
	// No deck after the word, and decks with login.
	for _, args := range [][]string{{"--deck"}, {"--local", "--deck"}, {"login", "--deck", "/var/log:r"}} {
		if _, err := Plan(args); err == nil || !strings.Contains(err.Error(), "gangway login") {
			t.Fatalf("%v gave %v, want the text on how to start", args, err)
		}
	}
}

// UNIT-START-11. Requirement: DECK-11.
func TestUNITSTART11_ADeckThatHoldsAFileOfGangwayItself(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	for _, folder := range []string{"home/.config/gangway", "home/.local/bin", "home/app", "var/log"} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	gangway := ownFiles{
		key:      filepath.Join(home, ".config/gangway/tailscale-auth-key"),
		settings: filepath.Join(home, ".config/gangway/settings"),
		program:  filepath.Join(home, ".local/bin/gangway"),
	}
	// The program is there. The key and the settings file are not yet.
	if err := os.WriteFile(gangway.program, []byte("program"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link-to-home")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	r := func(path string) wall.Deck { return wall.Deck{Path: path} }
	rw := func(path string) wall.Deck { return wall.Deck{Path: path, Write: true} }
	for _, c := range []struct {
		name  string
		decks []wall.Deck
		want  []string
	}{
		{"decks beside the files", []wall.Deck{r(filepath.Join(root, "var/log")), rw(filepath.Join(home, "app"))}, nil},
		{"the home folder to read", []wall.Deck{r(home)}, []string{warnKey}},
		{"the home folder to write", []wall.Deck{rw(home)}, []string{warnKey, warnSettings, warnProgram}},
		{"all of the host to write", []wall.Deck{rw("/")}, []string{warnKey, warnSettings, warnProgram}},
		{"all of the host to read", []wall.Deck{r("/")}, []string{warnKey}},
		{"a link to the home folder", []wall.Deck{rw(link)}, []string{warnKey, warnSettings, warnProgram}},
		{"the folder of the settings to read", []wall.Deck{r(filepath.Join(home, ".config/gangway"))}, []string{warnKey}},
		{"the folder of the settings to write", []wall.Deck{rw(filepath.Join(home, ".config"))}, []string{warnKey, warnSettings}},
		{"the folder of the program to write", []wall.Deck{rw(filepath.Join(home, ".local/bin"))}, []string{warnProgram}},
		{"the folder of the program to read", []wall.Deck{r(filepath.Join(home, ".local/bin"))}, nil},
		{"the program itself to write", []wall.Deck{rw(gangway.program)}, []string{warnProgram}},
		{"a folder whose name starts like the home folder", []wall.Deck{rw(home + "-other")}, nil},
		{"two decks that hold one file each", []wall.Deck{r(filepath.Join(home, ".config")), rw(filepath.Join(home, ".local"))}, []string{warnKey, warnProgram}},
		{"no deck", nil, nil},
	} {
		if got := gangway.warnings(c.decks); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	// A file of gangway that cannot be found gets no warning.
	if got := (ownFiles{}).warnings([]wall.Deck{rw("/")}); got != nil {
		t.Fatalf("with no file known, got %q", got)
	}
}

// UNIT-START-12. Requirement: DECK-12.
func TestUNITSTART12_ADeckTypedInALiveSession(t *testing.T) {
	root := t.TempDir()
	around, _ := wall.Open(nil)
	gangway := ownFiles{key: filepath.Join(root, "key")}
	deck, warnings, err := addDeck(around, ownFiles{key: "/nowhere/key"}, root+":r")
	if err != nil || deck != root+":r" || warnings != nil {
		t.Fatalf("got %q, %q, %v, want the deck and no warning", deck, warnings, err)
	}
	// A deck that holds the key gets its warning.
	deck, warnings, err = addDeck(around, gangway, root+"/:rw")
	if err != nil || deck != root+":rw" || !reflect.DeepEqual(warnings, []string{warnKey}) {
		t.Fatalf("got %q, %q, %v, want the deck and the warning for the key", deck, warnings, err)
	}
	// A deck that is written wrong, and one whose path is not there.
	for _, text := range []string{root + ":w", root, "relative:r", "~/x:r"} {
		if deck, _, err := addDeck(around, gangway, text); err == nil || deck != "" || !strings.Contains(err.Error(), text+" is not a deck") || !strings.Contains(err.Error(), wall.HowToWrite) {
			t.Fatalf("%q gave %q, %v, want an error that names it and says how a deck is written", text, deck, err)
		}
	}
	gone := filepath.Join(root, "gone")
	if deck, _, err := addDeck(around, gangway, gone+":r"); err == nil || deck != "" || !strings.Contains(err.Error(), gone+":r") || !strings.Contains(err.Error(), "is not there") {
		t.Fatalf("a deck that is not there gave %q, %v", deck, err)
	}
}

func TestDesignAndGoTestsMatch(t *testing.T) {
	designcheck.Match(t, "UNIT-START", "start_test.go")
}
