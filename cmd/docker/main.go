package main

import (
	"os"
	"os/exec"
	"syscall"
)

func main() {
	// Convert Windows paths in volume mount arguments for WSL compatibility
	convertedArgs := convertArgs(os.Args[1:])

	// Build the command: wsl docker [args...]
	args := append([]string{"docker"}, convertedArgs...)
	cmd := exec.Command("wsl", args...)

	// Forward stdin, stdout, stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		// Extract and forward the exit code
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				os.Exit(status.ExitStatus())
			}
		}
		// If we can't get the exit code, exit with 1
		os.Exit(1)
	}

	// Success
	os.Exit(0)
}
