package process

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// --- Public Messages ---

// BuildOutputMsg is a message containing a line of output from the build process.
// It includes the pipe it came from so the listener can be recursively called.
type BuildOutputMsg struct {
	Line string
	Pipe io.Reader
}

// BuildExitedMsg is a message sent when the build process has exited.
type BuildExitedMsg struct{ Err error }

// BuildErrorMsg is a message for asynchronous errors during process management.
type BuildErrorMsg struct{ Err error }

// ReturnToMenuMsg is a message used to signal a return to the main menu,
// typically after a build process view has timed out.
type ReturnToMenuMsg struct{}

// --- Process Struct ---

type BuildProcess struct {
	Command  string
	Args     []string
	WorkDir  string
	TaskName string

	cmd         *exec.Cmd
	stdout      io.ReadCloser
	stderr      io.ReadCloser
	mu          sync.Mutex
	outputLines []string
	outputLimit int
	done        bool
}

func NewBuildProcess(command string, args []string, workDir string, taskName string) *BuildProcess {
	return &BuildProcess{
		Command:     command,
		Args:        args,
		WorkDir:     workDir,
		TaskName:    taskName,
		outputLines: make([]string, 0),
		outputLimit: 2000,
	}
}

// --- Commands ---

// StartBuildProcess is a command that starts the build process and begins
// streaming its output.
func StartBuildProcess(bp *BuildProcess) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command(bp.Command, bp.Args...)
		cmd.Dir = bp.WorkDir

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return BuildErrorMsg{Err: err}
		}

		stderr, err := cmd.StderrPipe()
		if err != nil {
			return BuildErrorMsg{Err: err}
		}

		if err := cmd.Start(); err != nil {
			return BuildErrorMsg{Err: err}
		}

		// Safely store the running command
		bp.mu.Lock()
		bp.cmd = cmd
		bp.stdout = stdout
		bp.stderr = stderr
		bp.done = false
		bp.mu.Unlock()

		// Return a batch of commands to start listening to the pipes
		// and wait for the process to exit.
		return tea.Batch(
			ReadBuildPipeCmd(stdout),
			ReadBuildPipeCmd(stderr),
			AwaitBuildExitCmd(bp),
		)()
	}
}

// ReadBuildPipeCmd reads a single line from the given reader and returns it as a message.
func ReadBuildPipeCmd(r io.Reader) tea.Cmd {
	return func() tea.Msg {
		scanner := bufio.NewScanner(r)
		if scanner.Scan() {
			return BuildOutputMsg{Line: scanner.Text(), Pipe: r}
		}
		// Returning nil indicates the pipe has closed (EOF).
		return nil
	}
}

// AwaitBuildExitCmd waits for the process to exit and returns a message
// with the result.
func AwaitBuildExitCmd(bp *BuildProcess) tea.Cmd {
	return func() tea.Msg {
		bp.mu.Lock()
		cmd := bp.cmd
		bp.mu.Unlock()

		if cmd == nil {
			return BuildExitedMsg{Err: fmt.Errorf("command was not started")}
		}

		err := cmd.Wait()
		bp.mu.Lock()
		bp.done = true
		bp.mu.Unlock()
		return BuildExitedMsg{Err: err}
	}
}

// --- Methods ---

// Stop terminates the build process.
func (bp *BuildProcess) Stop() {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	if bp.cmd != nil && bp.cmd.Process != nil {
		bp.cmd.Process.Kill()
		bp.cmd.Wait() // Wait for the process to release resources
	}
}

// AddOutput records build output for later inspection.
func (bp *BuildProcess) AddOutput(line string) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	bp.outputLines = append(bp.outputLines, line)
	if len(bp.outputLines) > bp.outputLimit {
		bp.outputLines = bp.outputLines[len(bp.outputLines)-bp.outputLimit:]
	}
}

// GetRecentOutput returns the latest n lines of build output.
func (bp *BuildProcess) GetRecentOutput(n int) string {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	if n <= 0 || len(bp.outputLines) == 0 {
		return ""
	}
	if n > len(bp.outputLines) {
		n = len(bp.outputLines)
	}
	return strings.Join(bp.outputLines[len(bp.outputLines)-n:], "\n")
}

// IsDone reports whether the build process has finished.
func (bp *BuildProcess) IsDone() bool {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	return bp.done
}
