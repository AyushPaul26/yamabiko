package wire

import (
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"
)

// patience is how long a server has to leave, each time that it is asked in a stronger way.
const patience = 2 * time.Second

// Program is a server that runs on this computer.
type Program struct {
	In   io.WriteCloser
	cmd  *exec.Cmd
	once sync.Once
	gone chan struct{}
}

// Start runs a command. What it prints goes to out and to logs, a line at a time, and gone is called after
// the last one.
//
// A server can leave something behind that still has its output open. So it is over when the server
// leaves, and not when its output ends, which may never happen.
func Start(cmd *exec.Cmd, out, logs func(line []byte), gone func(error)) (*Program, error) {
	p := &Program{cmd: cmd, gone: make(chan struct{})}
	var err error
	if p.In, err = cmd.StdinPipe(); err != nil {
		return nil, err
	}
	heardOut, sayOut := io.Pipe()
	heardLogs, sayLogs := io.Pipe()
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = sayOut, sayLogs, patience
	ownGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var hearing sync.WaitGroup
	hearing.Go(func() { EachLine(heardOut, out) })
	hearing.Go(func() { EachLine(heardLogs, logs) })
	go func() {
		err := cmd.Wait()
		_, _ = sayOut.Close(), sayLogs.Close()
		hearing.Wait()
		sweep(cmd)
		if errors.Is(err, exec.ErrWaitDelay) { // the server left well, and only its output did not end
			err = nil
		}
		gone(err)
		close(p.gone)
	}()
	return p, nil
}

// Gone is closed when the server is not there any more.
func (p *Program) Gone() <-chan struct{} { return p.gone }

// Close asks the server to leave: first by ending its input, then with a signal, then by force.
func (p *Program) Close() {
	p.once.Do(func() {
		_ = p.In.Close()
		for _, harder := range []func(*exec.Cmd){interrupt, kill} {
			select {
			case <-p.gone:
				return
			case <-time.After(patience):
				harder(p.cmd)
			}
		}
	})
	<-p.gone
}
