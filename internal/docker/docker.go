package docker

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// runCompose executes a docker compose command in the provided directory
// and returns combined stdout/stderr output.
func runCompose(rootDir string, args ...string) (string, error) {
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Dir = rootDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(strings.Join([]string{
		strings.TrimSpace(stdout.String()),
		strings.TrimSpace(stderr.String()),
	}, "\n"))

	if err != nil {
		if output == "" {
			output = err.Error()
		}
		return output, fmt.Errorf("docker compose %s failed: %w", strings.Join(args, " "), err)
	}

	if output == "" {
		output = fmt.Sprintf("docker compose %s completed", strings.Join(args, " "))
	}

	return output, nil
}

func ComposeUp(rootDir string) (string, error) {
	return runCompose(rootDir, "up", "-d")
}

func ComposeDown(rootDir string) (string, error) {
	return runCompose(rootDir, "down")
}

func ComposeRestart(rootDir string) (string, error) {
	return runCompose(rootDir, "restart")
}

// ComposeStatus runs `docker compose ps` and returns each line of output.
func ComposeStatus(rootDir string) ([]string, error) {
	cmd := exec.Command("docker", "compose", "ps")
	cmd.Dir = rootDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(strings.Join([]string{
		strings.TrimSpace(stdout.String()),
		strings.TrimSpace(stderr.String()),
	}, "\n"))

	lines := []string{}
	if output != "" {
		lines = strings.Split(output, "\n")
	}

	if err != nil {
		// Return lines along with error so caller can show context.
		return lines, fmt.Errorf("docker compose ps: %w", err)
	}

	return lines, nil
}

// DockerAvailable checks if docker is installed and running
func DockerAvailable() bool {
	// Check if docker command exists
	cmd := exec.Command("docker", "--version")
	if err := cmd.Run(); err != nil {
		return false
	}

	// Check if docker daemon is running
	cmd = exec.Command("docker", "info")
	return cmd.Run() == nil
}

// DockerComposeAvailable checks if docker compose is available
func DockerComposeAvailable() bool {
	cmd := exec.Command("docker", "compose", "version")
	return cmd.Run() == nil
}
