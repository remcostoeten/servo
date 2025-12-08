package process

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// --- Public Messages ---

// ServerOutputMsg is a message containing a line of output from the server process.
// It includes the pipe it came from so the listener can be recursively called.
type ServerOutputMsg struct {
	Line    string
	Pipe    io.Reader
	Process *ServerProcess
}

// ServerExitedMsg is a message sent when the server process has exited.
type ServerExitedMsg struct {
	Err     error
	Process *ServerProcess
}

// ServerErrorMsg is a message for asynchronous errors during process management.
type ServerErrorMsg struct {
	Err     error
	Process *ServerProcess
}

// --- Process Struct ---

type ServerProcess struct {
	Command string
	Args    []string
	WorkDir string
	Port    string

	cmd         *exec.Cmd
	mu          sync.Mutex
	outputLines []string
	outputLimit int
	logFile     *os.File
	logFilePath string
}

func NewServerProcess(command string, args []string, workDir string) *ServerProcess {
	return &ServerProcess{
		Command:     command,
		Args:        args,
		WorkDir:     workDir,
		outputLines: make([]string, 0),
		outputLimit: 2000,
	}
}

// --- Commands ---

// StartServerProcess is a command that starts the server process and begins
// streaming its output.
func StartServerProcess(sp *ServerProcess) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command(sp.Command, sp.Args...)
		cmd.Dir = sp.WorkDir

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return ServerErrorMsg{Err: err, Process: sp}
		}

		stderr, err := cmd.StderrPipe()
		if err != nil {
			return ServerErrorMsg{Err: err, Process: sp}
		}

		if err := cmd.Start(); err != nil {
			return ServerErrorMsg{Err: err, Process: sp}
		}

		// Safely store the running command
		sp.mu.Lock()
		sp.cmd = cmd
		sp.mu.Unlock()

		// Return a batch of commands to start listening to the pipes
		// and wait for the process to exit.
		return tea.Batch(
			ReadPipeCmd(sp, stdout),
			ReadPipeCmd(sp, stderr),
			AwaitExitCmd(sp),
		)()
	}
}

// ReadPipeCmd reads a single line from the given reader and returns it as a message.
// The main update loop is responsible for calling this command again to continue streaming.
func ReadPipeCmd(sp *ServerProcess, r io.Reader) tea.Cmd {
	return func() tea.Msg {
		scanner := bufio.NewScanner(r)
		if scanner.Scan() {
			return ServerOutputMsg{Line: scanner.Text(), Pipe: r, Process: sp}
		}
		// Returning nil indicates the pipe has closed (EOF).
		// The AwaitExitCmd will handle the actual process exit.
		return nil
	}
}

// AwaitExitCmd waits for the process to exit and returns a message
// with the result.
func AwaitExitCmd(sp *ServerProcess) tea.Cmd {
	return func() tea.Msg {
		sp.mu.Lock()
		cmd := sp.cmd
		sp.mu.Unlock()

		if cmd == nil {
			return ServerExitedMsg{Err: fmt.Errorf("command was not started"), Process: sp}
		}

		err := cmd.Wait()
		sp.closeLogFile()
		return ServerExitedMsg{Err: err, Process: sp}
	}
}

// --- Methods ---

// Stop terminates the server process.
func (sp *ServerProcess) Stop() {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	if sp.cmd != nil && sp.cmd.Process != nil {
		// Attempt graceful shutdown first, then kill.
		// This will be implemented in a later step.
		sp.cmd.Process.Kill()
		sp.cmd.Wait() // Wait for the process to release resources
	}
	if sp.logFile != nil {
		sp.logFile.Close()
		sp.logFile = nil
	}
}

// DetectAndSetPort attempts to find a port in a line of output and sets it
// on the ServerProcess struct if found.
func (sp *ServerProcess) DetectAndSetPort(line string) {
	if sp.GetPort() != "" {
		return // Port already found
	}

	if port := extractPort(line); port != "" {
		sp.mu.Lock()
		if sp.Port == "" {
			sp.Port = port
		}
		sp.mu.Unlock()
	}
}

func (sp *ServerProcess) GetPort() string {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	return sp.Port
}

// extractPort uses regex to find a port number in a string.
func extractPort(line string) string {
	patterns := []string{
		`localhost:(\d+)`,
		`http://[^:]+:(\d+)`,
		`port (\d+)`,
		`0\.0\.0\.0:(\d+)`,
		`127\.0\.0\.1:(\d+)`,
		`:(\d{4,5})\b`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}

// AddOutput stores output in the in-memory buffer and writes to the log file if enabled.
func (sp *ServerProcess) AddOutput(line string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	sp.outputLines = append(sp.outputLines, line)
	if len(sp.outputLines) > sp.outputLimit {
		sp.outputLines = sp.outputLines[len(sp.outputLines)-sp.outputLimit:]
	}

	if sp.logFile != nil {
		sp.logFile.WriteString(line + "\n")
	}
}

// GetAllOutput returns the entire buffered log as a single string.
func (sp *ServerProcess) GetAllOutput() string {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	return strings.Join(sp.outputLines, "\n")
}

// GetRecentOutput returns the last n lines from the output buffer.
func (sp *ServerProcess) GetRecentOutput(n int) string {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	if n <= 0 || len(sp.outputLines) == 0 {
		return ""
	}

	if n > len(sp.outputLines) {
		n = len(sp.outputLines)
	}
	return strings.Join(sp.outputLines[len(sp.outputLines)-n:], "\n")
}

// EnableFileLogging writes output to the provided file path.
func (sp *ServerProcess) EnableFileLogging(path string) error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if path == "" {
		return fmt.Errorf("log path is empty")
	}

	if sp.logFile != nil {
		sp.logFile.Close()
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	sp.logFile = f
	sp.logFilePath = path
	return nil
}

// LogFilePath returns the file path being used for persistent logs.
func (sp *ServerProcess) LogFilePath() string {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	return sp.logFilePath
}

func (sp *ServerProcess) closeLogFile() {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	if sp.logFile != nil {
		sp.logFile.Close()
		sp.logFile = nil
	}
}
