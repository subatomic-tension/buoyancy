package backend

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Embed the ffmpeg binaries
//
//go:embed bin/**
var ffmpegBinaries embed.FS

// GetFFmpegPath extracts the appropriate ffmpeg binary for the current platform
func GetFFmpegPath() (string, error) {
	platform := runtime.GOOS

	var binaryPath string
	switch platform {
	case "darwin":
		binaryPath = "bin/darwin/ffmpeg"
	case "linux":
		binaryPath = "bin/linux/ffmpeg"
	case "windows":
		binaryPath = "bin/windows/ffmpeg.exe"
	default:
		return "", fmt.Errorf("unsupported platform: %s", platform)
	}

	// Extract the binary to a temporary directory
	tempDir := os.TempDir()
	ffmpegPath := filepath.Join(tempDir, filepath.Base(binaryPath))
	binaryData, err := ffmpegBinaries.ReadFile(binaryPath)
	if err != nil {
		return "", fmt.Errorf("failed to read embedded ffmpeg binary: %v", err)
	}

	// Write the binary to the temporary directory
	err = os.WriteFile(ffmpegPath, binaryData, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to write ffmpeg binary to temp dir: %v", err)
	}

	return ffmpegPath, nil
}

func getFFmpegInputArgs() (format string, input string) {
	os := runtime.GOOS

	switch os {
	case "darwin": // macOS
		format = "avfoundation"
		input = "1:" // Default screen input (adjust as needed)

	case "linux": // Linux
		format = "x11grab"
		input = ":0.0" // Default display (adjust as needed)

	case "windows": // Windows
		format = "dshow"
		input = "screen-capture-recorder"
	}
	return format, input
}
