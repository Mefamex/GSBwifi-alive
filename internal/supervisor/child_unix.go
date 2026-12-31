//go:build !windows

package supervisor

import (
	"os"
	"os/exec"
	"syscall"
)

// parentFD is the first of exec.Cmd.ExtraFiles in the child.
const parentFD = 3

// startTied starts cmd with the read end of a pipe whose write end only this
// process holds. The system closes it when this process dies, even by SIGKILL;
// WatchParent sees that in the child.
func startTied(cmd *exec.Cmd) (release func(), err error) {
	read, write, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.ExtraFiles = []*os.File{read}
	err = cmd.Start()
	_ = read.Close()
	if err != nil {
		_ = write.Close()
		return nil, err
	}
	return func() { _ = write.Close() }, nil
}

// forward passes sig on. After Ctrl+C the terminal has already sent it to both;
// a second one during the shutdown does no harm.
func forward(cmd *exec.Cmd, sig os.Signal) { _ = cmd.Process.Signal(sig) }

// WatchParent calls stop when the supervisor of this process is gone.
func WatchParent(stop func()) {
	if !Supervised() {
		return
	}
	syscall.CloseOnExec(parentFD)
	pipe := os.NewFile(parentFD, "supervisor")
	go func() {
		_, _ = pipe.Read(make([]byte, 1)) // nothing is ever written
		stop()
	}()
}
