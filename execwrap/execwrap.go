package execwrap

import "os/exec"

// Exec interface wraps the exec package functionality
type Exec interface {
	Command(name string, arg ...string) *exec.Cmd
	LookPath(file string) (string, error)
}

// ExecCmd interface wraps exec.Cmd functionality
type ExecCmd interface {
	Output() ([]byte, error)
	Run() error
	Start() error
	Wait() error
}

// RealExec implements the Exec interface using real exec calls
type RealExec struct{}

// NewExec creates a new RealExec instance
func NewExec() Exec {
	return &RealExec{}
}

// Command creates a new exec.Cmd
func (e *RealExec) Command(name string, arg ...string) *exec.Cmd {
	return exec.Command(name, arg...)
}

// LookPath searches for an executable file in PATH
func (e *RealExec) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}
