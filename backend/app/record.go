package backend

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

type recordingProcess interface {
	Start() error
	Signal(os.Signal) error
	Wait() error
}

type execRecordingProcess struct {
	cmd *exec.Cmd
}

func newExecRecordingProcess(name string, args ...string) recordingProcess {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return &execRecordingProcess{cmd: cmd}
}

func (p *execRecordingProcess) Start() error {
	return p.cmd.Start()
}

func (p *execRecordingProcess) Signal(signal os.Signal) error {
	return p.cmd.Process.Signal(signal)
}

func (p *execRecordingProcess) Wait() error {
	_, err := p.cmd.Process.Wait()
	return err
}

type ScreenRecord struct {
	cmd            recordingProcess
	commandFactory func(string, ...string) recordingProcess
	mu             sync.Mutex
	active         bool
}

func (s *ScreenRecord) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active {
		return fmt.Errorf("recording is already in progress")
	}
	platform := runtime.GOOS
	ffmpegPath, err := GetFFmpegPath(platform)
	if err != nil {
		return fmt.Errorf("failed to get ffmpeg binary: %v", err)
	}
	format, input := getFFmpegInputArgs(platform)
	// Define the output file and ffmpeg command
	outputFile := "screen_record.mp4"
	commandFactory := s.commandFactory
	if commandFactory == nil {
		commandFactory = newExecRecordingProcess
	}
	s.cmd = commandFactory(ffmpegPath,
		"-y", // Overwrite output file if it exists
		"-f", format,
		"-i", input, // Input display (adjust for your system)
		"-r", "30", // Frame rate
		"-s", "1920x1080", // Resolution (adjust as needed)
		outputFile,
	)

	// Start the ffmpeg process
	err = s.cmd.Start()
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
	err := s.cmd.Signal(os.Interrupt)
	if err != nil {
		return fmt.Errorf("failed to send interrupt signal: %v", err)
	}

	// Create a channel to wait for the process to exit
	done := make(chan error, 1)
	go func() {
		done <- s.cmd.Wait()
	}()

	// Set a timeout for the process to exit
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("failed to wait for process to exit: %v", err)
		}
	case <-time.After(30 * time.Second): // Timeout after 30 seconds
		err := s.cmd.Signal(os.Interrupt)
		if err != nil {
			return fmt.Errorf("failed to kill process after timeout: %v", err)
		}
		return fmt.Errorf("process killed after timeout")
	}

	s.active = false
	return nil
}
