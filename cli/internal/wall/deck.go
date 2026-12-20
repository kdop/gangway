// Package wall keeps a command inside the folders the user opened to it.
// The kernel does the keeping, with Landlock.
package wall

import (
	"errors"
	"path/filepath"
	"strings"
)

// Deck is a folder, or one file, that the user opens to commands.
type Deck struct {
	Path  string // a full path
	Write bool   // the mode rw. False: the mode r
}

// String writes the deck as the user does.
func (d Deck) String() string {
	if d.Write {
		return d.Path + ":rw"
	}
	return d.Path + ":r"
}

// HowToWrite says how a deck is written.
const HowToWrite = "a deck is a full path, a colon, and r or rw, such as /var/log:r"

// Parse reads a deck: a full path, a colon, and r or rw. The mode is what
// stands after the last colon, so a path may hold colons.
func Parse(text string) (Deck, error) {
	i := strings.LastIndex(text, ":")
	if i < 0 {
		return Deck{}, errors.New(HowToWrite)
	}
	path, mode := text[:i], text[i+1:]
	if mode != "r" && mode != "rw" {
		return Deck{}, errors.New(HowToWrite)
	}
	if !strings.HasPrefix(path, "/") {
		return Deck{}, errors.New("a deck needs a full path, from /: " + HowToWrite)
	}
	return Deck{Path: filepath.Clean(path), Write: mode == "rw"}, nil
}
