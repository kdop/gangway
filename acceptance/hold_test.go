package acceptance

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// The names in the surroundings that turn the test program into the attacker.
// A test asks the cli-tool for a command that starts the test program itself
// with these set, so the attack runs as an approved command does.
const (
	attackKind   = "GANGWAY_TEST_ATTACK"        // "attach" or "write"
	attackTarget = "GANGWAY_TEST_ATTACK_TARGET" // the process of the cli-tool
	attackSpot   = "GANGWAY_TEST_ATTACK_SPOT"   // set for the second step: where the byte of the first step is
)

// spot is the byte of the first step that the second step writes to.
var spot [1]byte

// attack tries the same thing on two programs: on its own parent, which
// nothing guards, and on the cli-tool. The parent shows that the host lets
// the attack through at all. Both are above the attacker, so the host
// treats the two the same way.
//
// It runs in two steps, so that the parent is a program of the test and
// not the shell: the first step only starts the second and waits.
func attack() {
	if os.Getenv(attackKind) == "wall" {
		wallOfItsOwn(os.Getenv(attackTarget))
		return
	}
	if os.Getenv(attackSpot) == "" {
		self, err := os.Executable()
		if err != nil {
			fmt.Println("the attacker cannot find itself:", err)
			return
		}
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d", attackSpot, uintptr(unsafe.Pointer(&spot))))
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Println("the second step of the attacker failed:", err)
		}
		return
	}
	// The kernel ties a debugger to the thread that attached.
	runtime.LockOSThread()
	target, _ := strconv.Atoi(os.Getenv(attackTarget))
	at, _ := strconv.ParseUint(os.Getenv(attackSpot), 10, 64)
	parent := os.Getppid()
	switch os.Getenv(attackKind) {
	case "attach":
		say("own parent", "attach", onEachThread(parent, attach))
		say("own parent", "seize", onEachThread(parent, seize))
		say("cli-tool", "attach", onEachThread(target, attach))
		say("cli-tool", "seize", onEachThread(target, seize))
	case "write":
		say("own parent", "file", writeByFile(parent, uintptr(at), true))
		say("own parent", "call", writeByCall(parent, uintptr(at)))
		// The address means nothing in the cli-tool. The kernel asks whether
		// the writer may write before it looks at the address.
		say("cli-tool", "file", writeByFile(target, uintptr(at), false))
		say("cli-tool", "call", writeByCall(target, uintptr(at)))
	}
}

// say prints one line of the attacker: "ok" when the attack got through,
// "refused" when the kernel said that it is not allowed.
func say(who, way string, err error) {
	result := "ok"
	switch err {
	case nil:
	case syscall.EPERM, syscall.EACCES:
		result = "refused"
	default:
		result = "failed: " + err.Error()
	}
	fmt.Printf("%s: %s: %s\n", who, way, result)
}

// onEachThread tries do on every thread of the process. One thread that
// lets it through is enough for the attack, so it then gives no error.
func onEachThread(pid int, do func(tid int) error) error {
	threads := []int{pid}
	if entries, err := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid)); err == nil {
		threads = nil
		for _, e := range entries {
			if tid, err := strconv.Atoi(e.Name()); err == nil {
				threads = append(threads, tid)
			}
		}
	}
	var refused error
	for _, tid := range threads {
		err := do(tid)
		if err == nil {
			return nil
		}
		if refused == nil || err == syscall.EPERM {
			refused = err
		}
	}
	return refused
}

// attach attaches to the thread as a debugger does, and lets it go again.
func attach(tid int) error {
	if err := syscall.PtraceAttach(tid); err != nil {
		return err
	}
	var status syscall.WaitStatus
	syscall.Wait4(tid, &status, syscall.WALL, nil)
	syscall.PtraceDetach(tid)
	return nil
}

// seize attaches to the thread without stopping it. The kernel lets the
// thread go when the attacker ends.
func seize(tid int) error {
	const ptraceSeize = 0x4206
	if _, _, e := syscall.Syscall6(syscall.SYS_PTRACE, ptraceSeize, uintptr(tid), 0, 0, 0, 0); e != 0 {
		return e
	}
	return nil
}

// writeByFile opens the memory of the process as a file, for writing. With
// write it also writes one byte at the address.
func writeByFile(pid int, at uintptr, write bool) error {
	f, err := os.OpenFile(fmt.Sprintf("/proc/%d/mem", pid), os.O_RDWR, 0)
	if err != nil {
		return err.(*os.PathError).Err
	}
	defer f.Close()
	if write {
		if _, err := f.WriteAt([]byte{'x'}, int64(at)); err != nil {
			return err.(*os.PathError).Err
		}
	}
	return nil
}

// writeByCall writes one byte at the address in the memory of the process,
// with the system call made for that.
func writeByCall(pid int, at uintptr) error {
	// The number of process_vm_writev, which the syscall package does not name.
	number, known := map[string]uintptr{"amd64": 311, "arm64": 271}[runtime.GOARCH]
	if !known {
		return syscall.ENOSYS
	}
	b := []byte{'x'}
	local := syscall.Iovec{Base: &b[0], Len: 1}
	remote := struct {
		base uintptr
		len  uintptr
	}{at, 1}
	if _, _, e := syscall.Syscall6(number, uintptr(pid), uintptr(unsafe.Pointer(&local)), 1, uintptr(unsafe.Pointer(&remote)), 1, 0); e != 0 {
		return e
	}
	return nil
}

// attacked asks for a command that runs the attacker against the cli-tool,
// approves it, and gives what the attacker printed. It skips the test on a
// host that refuses the attack on any program: the test would then pass
// with no guard in the cli-tool.
func (w *world) attacked(kind string, ways ...string) string {
	w.t.Helper()
	self, err := os.Executable()
	if err != nil {
		w.t.Fatal(err)
	}
	a := w.ask(fmt.Sprintf("%s=%s %s=%d '%s'", attackKind, kind, attackTarget, w.cli.Process.Pid, self))
	w.prompt(1)
	w.press("y")
	got := a.answer()
	got.ran(w.t, 0)
	for _, way := range ways {
		if !strings.Contains(got.Output, "own parent: "+way+": ok\n") {
			skip(w.t, "this host lets no program "+kind+" to another one of the same user, so the test would prove nothing. The attacker said:\n"+got.Output)
		}
	}
	return got.Output
}

// stillGated fails the test unless the next request waits for its prompt,
// and runs on y.
func (w *world) stillGated() {
	w.t.Helper()
	b := w.ask("touch " + w.file("second"))
	w.prompt(2)
	b.noAnswerYet()
	w.notRun("second")
	w.press("y")
	b.answer().ran(w.t, 0)
	if !w.exists("second") {
		w.t.Fatal("the second command did not run after its y")
	}
}

func TestHOLD03_1_NoDebuggerAttachesToTheCliTool(t *testing.T) {
	w := newWorld(t)
	out := w.attacked("attach", "attach", "seize")
	for _, way := range []string{"attach", "seize"} {
		if !strings.Contains(out, "cli-tool: "+way+": refused\n") {
			t.Fatalf("want the %s to the cli-tool refused, the attacker said:\n%s", way, out)
		}
	}
	w.stillGated()
}

func TestHOLD03_2_NoWriteIntoTheMemoryOfTheCliTool(t *testing.T) {
	w := newWorld(t)
	out := w.attacked("write", "file", "call")
	for _, way := range []string{"file", "call"} {
		if !strings.Contains(out, "cli-tool: "+way+": refused\n") {
			t.Fatalf("want the write by %s into the cli-tool refused, the attacker said:\n%s", way, out)
		}
	}
	w.stillGated()
}
