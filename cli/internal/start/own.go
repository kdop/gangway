package start

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kdop/gangway/cli/internal/wall"
)

// The three warnings for a deck that holds a file of gangway itself.
const (
	warnKey      = "warning: a command can read the Tailscale auth key of this host"
	warnSettings = "warning: a command can change the settings of gangway"
	warnProgram  = "warning: a command can replace the gangway program"
)

// ownFiles are the files of gangway itself on this host.
type ownFiles struct {
	key      string // the auth key file
	settings string // the user's settings file
	program  string // the cli-tool
}

// warnings says what a command can do to the files of gangway itself
// through these decks. It is for the screen only: the wall does not ask it.
func (o ownFiles) warnings(decks []wall.Deck) []string {
	var key, settings, program bool
	for _, d := range decks {
		deck := realPath(d.Path)
		key = key || holds(deck, o.key)
		// A deck to write lets a command put a new file in the place of the
		// old one, also when there is none yet.
		settings = settings || d.Write && holds(deck, o.settings)
		program = program || d.Write && holds(deck, o.program)
	}
	var all []string
	if key {
		all = append(all, warnKey)
	}
	if settings {
		all = append(all, warnSettings)
	}
	if program {
		all = append(all, warnProgram)
	}
	return all
}

// holds tells whether the file is the deck, or lies in it. The deck is a
// real path already.
func holds(deck, file string) bool {
	if file == "" {
		return false
	}
	file = realPath(file)
	return file == deck || strings.HasPrefix(file, strings.TrimSuffix(deck, "/")+"/")
}

// realPath follows the links in a path. Where the end of the path is not
// there, it follows the links of the part that is.
func realPath(path string) string {
	path = filepath.Clean(path)
	rest := ""
	for {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(real, rest)
		}
		if path == "/" || path == "." {
			return filepath.Join(path, rest)
		}
		rest = filepath.Join(filepath.Base(path), rest)
		path = filepath.Dir(path)
	}
}

// own finds the files of gangway itself. One that cannot be found is left
// empty, and gets no warning.
func own(settingsFile, keyFile string) ownFiles {
	program, _ := os.Executable()
	return ownFiles{key: keyFile, settings: settingsFile, program: program}
}

// addDeck opens one more deck in the wall, from the text the user typed. It
// gives the deck as it is written, and the warnings for it.
func addDeck(around *wall.Wall, gangway ownFiles, text string) (string, []string, error) {
	d, err := wall.Parse(text)
	if err != nil {
		return "", nil, fmt.Errorf("%s is not a deck: %w", text, err)
	}
	if !around.Add(d) {
		return "", nil, fmt.Errorf("the path of %s is not there", d)
	}
	return d.String(), gangway.warnings([]wall.Deck{d}), nil
}
