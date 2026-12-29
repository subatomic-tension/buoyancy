package backend

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

type ScreenRecord struct {
	cmd    *exec.Cmd  // To store the ffmpeg command process
	mu     sync.Mutex // To ensure thread-safe access to the cmd
	active bool       // To track if recording is active
}

func (s *ScreenRecord) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active {
		return fmt.Errorf("recording is already in progress")
	}
	format, input := getFFmpegInputArgs()
	// Define the output file and ffmpeg command
	outputFile := "screen_record.mp4"
	s.cmd = exec.Command("ffmpeg",
		"-y", // Overwrite output file if it exists
		"-f", format,
		"-i", input, // Input display (adjust for your system)
		"-r", "30", // Frame rate
		"-s", "1920x1080", // Resolution (adjust as needed)
		outputFile,
	)

	// Redirect ffmpeg output to avoid cluttering the console
	s.cmd.Stdout = os.Stdout
	s.cmd.Stderr = os.Stderr

	// Start the ffmpeg process
	err := s.cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start recording: %w", err)
	}

	s.active = true
	return nil
}

func (s *ScreenRecord) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return fmt.Errorf("no recording is in progress")
	}

	// Send an interrupt signal (SIGINT) to the ffmpeg process
	err := s.cmd.Process.Signal(os.Interrupt)
	if err != nil {
		return fmt.Errorf("failed to send interrupt signal: %v", err)
	}

	// Create a channel to wait for the process to exit
	done := make(chan error, 1)
	go func() {
		_, err := s.cmd.Process.Wait()
		done <- err
	}()

	// Set a timeout for the process to exit
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("failed to wait for process to exit: %v", err)
		}
	case <-time.After(30 * time.Second): // Timeout after 30 seconds
		err := s.cmd.Process.Signal(os.Interrupt)
		if err != nil {
			return fmt.Errorf("failed to kill process after timeout: %v", err)
		}
		return fmt.Errorf("process killed after timeout")
	}

	s.active = false
	return nil
}

func getFFmpegInputArgs() (format string, input string) {
	os := runtime.GOOS

	switch os {
	case "darwin": // macOS
		format = "avfoundation"
		input = "'1:'" // Default screen input (adjust as needed)

	case "linux": // Linux
		format = "x11grab"
		input = ":0.0" // Default display (adjust as needed)

	case "windows": // Windows
		format = "dshow"
		input = "screen-capture-recorder"
	}
	return format, input
}
