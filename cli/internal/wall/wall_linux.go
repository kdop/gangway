package wall

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Word is the first word after the program's name that makes the program
// put up the wall around itself and then turn into the command. Only the
// cli-tool starts itself that way.
const Word = "--behind-the-wall"

// The kernel must know how to shut the emptying of a file, or a command
// could empty any file of the user. Kernels from 6.2 on do.
const oldestKind = 3

// The rights of Landlock, in two sets and the ones that fit a single file.
const (
	read = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR

	write = unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_TRUNCATE |
		unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE | unix.LANDLOCK_ACCESS_FS_REFER |
		unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_SYM |
		unix.LANDLOCK_ACCESS_FS_MAKE_SOCK | unix.LANDLOCK_ACCESS_FS_MAKE_FIFO |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK

	fitsFile = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_READ_FILE |
		unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_TRUNCATE | unix.LANDLOCK_ACCESS_FS_IOCTL_DEV

	// Known to kernels from 6.10 on only.
	deviceCalls     = unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
	deviceCallsKind = 5
)

// base is open to every command, with no deck.
var base = []Deck{
	{Path: "/usr"}, {Path: "/bin"}, {Path: "/sbin"}, {Path: "/lib"}, {Path: "/lib64"},
	{Path: "/proc"}, {Path: "/dev/urandom"}, {Path: "/dev/zero"},
	{Path: "/dev/null", Write: true},
}

// kind asks the kernel which Landlock it has.
func kind() (int, error) {
	if noLandlock() {
		return 0, unix.ENOSYS
	}
	v, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return 0, errno
	}
	return int(v), nil
}

// Supported tells whether this host can keep the wall. The error says why
// not.
func Supported() error { return supported(kind()) }

func supported(kind int, err error) error {
	switch {
	case errors.Is(err, unix.ENOSYS), errors.Is(err, unix.EOPNOTSUPP):
		return errors.New("this host is not supported: its kernel has no Landlock, which keeps a command inside the decks")
	case err != nil:
		return fmt.Errorf("this host is not supported: its kernel does not say which Landlock it has: %w", err)
	case kind < oldestKind:
		return errors.New("this host is not supported: the Landlock of its kernel is too old to keep a command inside the decks. A kernel from 6.2 on is needed")
	}
	return nil
}

// Wall is the base and the decks of a session, each tied to the file that
// was there when the wall was made.
type Wall struct {
	doors []door
}

type door struct {
	file  *os.File
	write bool
}

// Open makes the wall. A deck whose path is not there is left out and
// given back.
func Open(decks []Deck) (*Wall, []Deck) {
	w := &Wall{}
	var skipped []Deck
	for _, d := range base {
		w.open(d)
	}
	for _, d := range decks {
		if !w.open(d) {
			skipped = append(skipped, d)
		}
	}
	return w, skipped
}

// Add opens one more deck, for every command that starts from now on. It
// tells whether the path was there.
func (w *Wall) Add(d Deck) bool { return w.open(d) }

// open ties a deck to the file its path leads to now. A command that later
// puts another file in that place does not move the deck.
func (w *Wall) open(d Deck) bool {
	f, err := os.OpenFile(d.Path, unix.O_PATH, 0)
	if err != nil {
		return false
	}
	w.doors = append(w.doors, door{f, d.Write})
	return true
}

// Command gives the command, to be started behind the wall: this program
// itself, which puts up the wall and then turns into the shell.
func (w *Wall) Command(shell, command string) *exec.Cmd {
	// The program that runs now, also when its file was replaced since.
	cmd := exec.Command("/proc/self/exe", Word)
	cmd.Args[0] = "gangway"
	for _, d := range w.doors {
		mode := "r"
		if d.write {
			mode = "rw"
		}
		cmd.Args = append(cmd.Args, mode)
		cmd.ExtraFiles = append(cmd.ExtraFiles, d.file)
	}
	cmd.Args = append(cmd.Args, "--", shell, "-c", command)
	return cmd
}

// Behind puts up the wall around this program and turns it into the
// command. words are the words after Word: a mode for each open file that
// was handed over, "--", then the shell and its words. It comes back only
// when that failed, with the exit code.
func Behind(words []string) int {
	fail := func(what string, err error) int {
		fmt.Fprintf(os.Stderr, "gangway: cannot put up the wall around the command: %s: %v\n", what, err)
		return 126
	}
	// The wall holds for the thread that puts it up, and the command starts
	// from that thread.
	runtime.LockOSThread()

	doors := 0
	for doors < len(words) && words[doors] != "--" {
		doors++
	}
	if doors+1 >= len(words) {
		return fail("the words", errors.New("no command"))
	}
	shell := words[doors+1:]

	k, err := kind()
	if err := supported(k, err); err != nil {
		return fail("the kernel", err)
	}
	all, more := uint64(read|write), uint64(write)
	if k >= deviceCallsKind {
		all |= deviceCalls
		more |= deviceCalls
	}

	rules, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&all)), unsafe.Sizeof(all), 0)
	if errno != 0 {
		return fail("the rules", errno)
	}
	// The files handed over come after input, output and error output.
	const first = 3
	for i := 0; i < doors; i++ {
		fd := first + i
		rights := uint64(read)
		switch words[i] {
		case "r":
		case "rw":
			rights |= more
		default:
			return fail("the words", errors.New("a mode that is not r or rw"))
		}
		var st unix.Stat_t
		if err := unix.Fstat(fd, &st); err != nil {
			return fail("a deck", err)
		}
		if st.Mode&unix.S_IFMT != unix.S_IFDIR {
			rights &= fitsFile
		}
		// What the kernel reads: the rights, then the open file.
		var rule [12]byte
		*(*uint64)(unsafe.Pointer(&rule[0])) = rights & all
		*(*int32)(unsafe.Pointer(&rule[8])) = int32(fd)
		if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, rules, unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&rule[0])), 0, 0, 0); errno != 0 {
			return fail("a deck", errno)
		}
		// The command must not get the open file.
		unix.CloseOnExec(fd)
	}
	// The kernel takes a wall only from a program that can gain no rights.
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fail("the rights", err)
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, rules, 0, 0); errno != 0 {
		return fail("the wall", errno)
	}
	unix.Close(int(rules))

	err = unix.Exec(shell[0], shell, os.Environ())
	fmt.Fprintf(os.Stderr, "gangway: cannot start %s behind the wall: %v\n", shell[0], err)
	return 127
}
