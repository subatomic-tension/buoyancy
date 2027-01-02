package backend

import (
	"os"
	"testing"
)

func TestGetFFmpegPath(t *testing.T) {
	// Define test cases
	testCases := []struct {
		platform       string
		expectedSuffix string
	}{
		{"darwin", "ffmpeg"},
		{"windows", "ffmpeg.exe"},
	}

	for _, tc := range testCases {
		t.Run(tc.platform, func(t *testing.T) {
			// Call the function with the test case platform
			ffmpegPath, err := GetFFmpegPath(tc.platform)

			// Check for errors
			if err != nil {
				t.Fatalf("GetFFmpegPath(%q) returned an error: %v", tc.platform, err)
			}

			// Check if the path is valid
			if _, err := os.Stat(ffmpegPath); os.IsNotExist(err) {
				t.Fatalf("GetFFmpegPath(%q) returned a path that does not exist: %s", tc.platform, ffmpegPath)
			}

			// Check if the path corresponds to the correct platform
			if !endsWith(ffmpegPath, tc.expectedSuffix) {
				t.Errorf("GetFFmpegPath(%q) returned an unexpected path: got %s, want suffix %s", tc.platform, ffmpegPath, tc.expectedSuffix)
			}
		})
	}
}

// Helper function to check if a string ends with a suffix
func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}
