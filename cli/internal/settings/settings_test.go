package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kdop/gangway/cli/internal/wall"
	"github.com/kdop/gangway/shared/designcheck"
)

// write makes a settings file in a scratch folder and gives its path.
func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// wantError checks that the file gives an error that holds each of these
// words, and that no value from the file is used.
func wantError(t *testing.T, text string, words ...string) {
	t.Helper()
	got, err := Load(write(t, text))
	if err == nil {
		t.Fatalf("no error for the file:\n%s", text)
	}
	for _, w := range words {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("the error %q does not hold %q", err, w)
		}
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Fatalf("a value from a file with a mistake was used: %+v", got)
	}
}

// UNIT-SETTINGS-01. Requirement: LIM-06.
func TestUNITSETTINGS01_TheStartingValues(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "not-there"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Fatalf("with no file the values are %+v, want the starting values", got)
	}

	// The starting values must be the ones in docs/requirements.md.
	doc, err := os.ReadFile("../../../docs/requirements.md")
	if err != nil {
		t.Fatal(err)
	}
	table := map[string]string{}
	for _, row := range regexp.MustCompile("(?m)^\\| `([A-Z_]+)` \\| ([^|]+) \\|").FindAllStringSubmatch(string(doc), -1) {
		table[row[1]] = strings.Trim(strings.TrimSpace(row[2]), "`")
	}
	for name, have := range map[string]string{
		"COMMAND_SHELL":             got.CommandShell,
		"COMMAND_TIME_LIMIT":        words(got.CommandTimeLimit),
		"QUESTION_WAIT":             words(got.QuestionWait),
		"KILL_WAIT":                 words(got.KillWait),
		"PROMPT_MIN_SHOW":           words(got.PromptMinShow),
		"DOUBLE_CTRL_C_WINDOW":      words(got.DoubleCtrlCWindow),
		"MAX_WAITING_REQUESTS":      "20",
		"CONTROLLER_TAILSCALE_NAME": got.ControllerName,
		"JOIN_TIMEOUT":              words(got.JoinTimeout),
		"SESSION_LENGTH":            strconv.FormatFloat(got.SessionLength.Minutes(), 'f', -1, 64) + " minutes",
		"EXTEND_WAIT":               words(got.ExtendWait),
		"LOG_FILE_SIZE":             strconv.FormatInt(got.LogFileSize/1000/1000, 10) + " MB",
		"LOG_FILES_KEPT":            strconv.Itoa(got.LogFilesKept),
	} {
		if table[name] != have {
			t.Errorf("%s starts at %q in the code and %q in docs/requirements.md", name, have, table[name])
		}
	}
	if got.MaxWaitingRequests != 20 {
		t.Errorf("MAX_WAITING_REQUESTS starts at %d", got.MaxWaitingRequests)
	}
}

// words writes a time the way the table of docs/requirements.md does.
func words(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + " seconds"
}

// UNIT-SETTINGS-02. Requirement: LIM-06.
func TestUNITSETTINGS02_TheFileChangesEveryValue(t *testing.T) {
	got, err := Load(write(t, `CONTROLLER_TAILSCALE_NAME=my-controller
JOIN_TIMEOUT=10s
COMMAND_SHELL=/bin/bash
COMMAND_TIME_LIMIT=90s
QUESTION_WAIT=45s
KILL_WAIT=5s
PROMPT_MIN_SHOW=250ms
DOUBLE_CTRL_C_WINDOW=3s
MAX_WAITING_REQUESTS=7
SESSION_LENGTH=45m
EXTEND_WAIT=20s
LOG_FILE_SIZE=3MB
LOG_FILES_KEPT=9
`))
	if err != nil {
		t.Fatal(err)
	}
	want := Settings{
		ControllerName:     "my-controller",
		JoinTimeout:        10 * time.Second,
		CommandShell:       "/bin/bash",
		CommandTimeLimit:   90 * time.Second,
		QuestionWait:       45 * time.Second,
		KillWait:           5 * time.Second,
		PromptMinShow:      250 * time.Millisecond,
		DoubleCtrlCWindow:  3 * time.Second,
		MaxWaitingRequests: 7,
		SessionLength:      45 * time.Minute,
		ExtendWait:         20 * time.Second,
		LogFileSize:        3 * 1000 * 1000,
		LogFilesKept:       9,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// UNIT-SETTINGS-03. Requirement: LIM-06.
func TestUNITSETTINGS03_NotesAndSpaces(t *testing.T) {
	got, err := Load(write(t, "# a note\n\n   COMMAND_TIME_LIMIT   =   2m  \n\t# another\nMAX_WAITING_REQUESTS=3"))
	if err != nil {
		t.Fatal(err)
	}
	if got.CommandTimeLimit != 2*time.Minute || got.MaxWaitingRequests != 3 {
		t.Fatalf("got %+v", got)
	}
}

// UNIT-SETTINGS-04. Requirement: LIM-06.
func TestUNITSETTINGS04_AnUnknownName(t *testing.T) {
	wantError(t, "COMMAND_TIME_LIMIT=90s\nCOMAND_SHELL=/bin/bash\n", "line 2", "COMAND_SHELL")
}

// UNIT-SETTINGS-05. Requirement: LIM-06.
func TestUNITSETTINGS05_AValueThatDoesNotFit(t *testing.T) {
	for _, line := range []string{
		"COMMAND_TIME_LIMIT=90",
		"QUESTION_WAIT=0s",
		"KILL_WAIT=-2s",
		"DOUBLE_CTRL_C_WINDOW=soon",
		"MAX_WAITING_REQUESTS=many",
		"MAX_WAITING_REQUESTS=-1",
		"PROMPT_MIN_SHOW=-1s",
		"COMMAND_TIME_LIMIT=",
	} {
		wantError(t, "# first line\n"+line+"\n", "line 2")
	}
}

// UNIT-SETTINGS-06. Requirement: GATE-11.
func TestUNITSETTINGS06_TheShellMustBeAFullPath(t *testing.T) {
	wantError(t, "COMMAND_SHELL=sh\n", "line 1", "COMMAND_SHELL")
	wantError(t, "COMMAND_SHELL=\n", "line 1")
}

// UNIT-SETTINGS-07. Requirement: LIM-06.
func TestUNITSETTINGS07_ANameSetTwice(t *testing.T) {
	wantError(t, "KILL_WAIT=2s\nQUESTION_WAIT=30s\nKILL_WAIT=9s\n", "line 3", "twice")
}

// UNIT-SETTINGS-08. Requirement: LIM-06.
func TestUNITSETTINGS08_ALineWithNoEqualsSign(t *testing.T) {
	wantError(t, "KILL_WAIT 2s\n", "line 1")
}

// UNIT-SETTINGS-09. Requirement: LIM-06.
func TestUNITSETTINGS09_WhereTheFileIs(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/somewhere/config")
	if got, _ := UserFile(); got != "/somewhere/config/gangway/settings" {
		t.Fatalf("the file is %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/someone")
	if got, _ := UserFile(); got != "/home/someone/.config/gangway/settings" {
		t.Fatalf("the file is %q", got)
	}
}

// UNIT-SETTINGS-10. Requirement: GATE-13.
func TestUNITSETTINGS10_TheLineNeedsRoomForOne(t *testing.T) {
	wantError(t, "MAX_WAITING_REQUESTS=0\n", "line 1")
}

// UNIT-SETTINGS-11. Requirement: GATE-14.
func TestUNITSETTINGS11_PromptMinShowMayBeZero(t *testing.T) {
	got, err := Load(write(t, "PROMPT_MIN_SHOW=0s\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.PromptMinShow != 0 {
		t.Fatalf("PROMPT_MIN_SHOW is %v, want 0", got.PromptMinShow)
	}
}

// UNIT-SETTINGS-12. Requirement: HOST-06.
func TestUNITSETTINGS12_TheControllersNameMustBeAName(t *testing.T) {
	for _, value := range []string{"", "My-Controller", "gangway controller", "http://gangway-controller", "gangway.example.com", "-gangway", "gangway-", "a\x1b[2J"} {
		wantError(t, "CONTROLLER_TAILSCALE_NAME="+value+"\n", "line 1")
	}
}

// UNIT-SETTINGS-13. Requirement: HOST-08.
func TestUNITSETTINGS13_TheControllersAddressIsNoSettingAnyMore(t *testing.T) {
	wantError(t, "CONTROLLER_ADDRESS=http://127.0.0.1:8642\n", "line 1", "CONTROLLER_ADDRESS")
}

// UNIT-SETTINGS-14. Requirement: LEN-01, LEN-04.
func TestUNITSETTINGS14_TheSessionLengthAndTheExtendWait(t *testing.T) {
	got, err := Load(write(t, "SESSION_LENGTH = 10m\nEXTEND_WAIT = 20s\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.SessionLength != 10*time.Minute || got.ExtendWait != 20*time.Second {
		t.Fatalf("got %s and %s, want ten minutes and twenty seconds", got.SessionLength, got.ExtendWait)
	}
	for _, name := range []string{"SESSION_LENGTH", "EXTEND_WAIT"} {
		for _, bad := range []string{"0s", "-5m", "30"} {
			wantError(t, name+" = "+bad+"\n", "line 1", name)
		}
	}
}

// UNIT-SETTINGS-23. Requirement: LOG-05.
func TestUNITSETTINGS23_TheSizeAndTheNumberOfLogFiles(t *testing.T) {
	for value, want := range map[string]int64{"1KB": 1000, "1000B": 1000, "500KB": 500 * 1000, "10MB": 10 * 1000 * 1000, "10 MB": 10 * 1000 * 1000, "2GB": 2 * 1000 * 1000 * 1000} {
		got, err := Load(write(t, "LOG_FILE_SIZE = "+value+"\nLOG_FILES_KEPT = 1"))
		if err != nil || got.LogFileSize != want || got.LogFilesKept != 1 {
			t.Fatalf("%s gives %d and %v, want %d", value, got.LogFileSize, err, want)
		}
	}
	for _, value := range []string{"", "10", "10 mb", "MB", "-1MB", "+1MB", "1.5MB", "0KB", "999B", "1TB", "99999999999999999999MB", "9223372036854775807GB"} {
		wantError(t, "COMMAND_TIME_LIMIT = 90s\nLOG_FILE_SIZE = "+value, "line 2", "LOG_FILE_SIZE")
	}
	for _, value := range []string{"", "0", "-1", "101", "two", "1.5"} {
		wantError(t, "LOG_FILES_KEPT = "+value, "line 1", "LOG_FILES_KEPT")
	}
}

// UNIT-SETTINGS-23. Requirement: DECK-07.
func TestUNITSETTINGS23_TheDecksOfTheFile(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	got, err := Load(write(t, "DECK = /var/log:r\nSESSION_LENGTH = 10m\nDECK = ~/my app, v:2:rw\n  DECK   =   ~:r  \nDECK = /srv/:rw\n"))
	want := []wall.Deck{{Path: "/var/log"}, {Path: "/home/someone/my app, v:2", Write: true}, {Path: "/home/someone"}, {Path: "/srv", Write: true}}
	if err != nil || !reflect.DeepEqual(got.Decks, want) || got.SessionLength != 10*time.Minute {
		t.Fatalf("got %+v and %v, %v, want %+v", got.Decks, got.SessionLength, err, want)
	}
	// With no DECK line there is no deck.
	if got, err := Load(write(t, "SESSION_LENGTH = 10m\n")); err != nil || got.Decks != nil {
		t.Fatalf("got %+v, %v, want no deck", got.Decks, err)
	}
	// A deck that is written wrong: the error names the file, the line and
	// the deck, and no value of the file is used.
	for _, deck := range []string{"/var/log:w", "/var/log", "/var/log:", "log:r", "./log:r", "~log:r", "~someone/log:r", ":r", ""} {
		path := write(t, "SESSION_LENGTH = 10m\nDECK = /srv:r\nDECK = "+deck+"\n")
		got, err := Load(path)
		if err == nil || !strings.Contains(err.Error(), path+", line 3: ") || !strings.Contains(err.Error(), wall.HowToWrite) {
			t.Fatalf("the deck %q gave %v, want an error with the file, the line and how a deck is written", deck, err)
		}
		if deck != "" && !strings.Contains(err.Error(), "DECK "+deck+" is not a deck") {
			t.Fatalf("the deck %q gave %v, want an error that names it", deck, err)
		}
		if !reflect.DeepEqual(got, Default()) {
			t.Fatalf("the deck %q: values of a file with a mistake were used: %+v", deck, got)
		}
	}
	// Every other name may still come once only.
	if _, err := Load(write(t, "DECK = /a:r\nDECK = /b:r\nKILL_WAIT = 1s\nKILL_WAIT = 2s\n")); err == nil || !strings.Contains(err.Error(), "line 4: KILL_WAIT is set twice") {
		t.Fatalf("a name set twice gave %v", err)
	}
}

func TestDesignAndGoTestsMatch(t *testing.T) {
	designcheck.Match(t, "UNIT-SETTINGS", "settings_test.go", "admin_test.go")
}
