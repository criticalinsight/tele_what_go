package bridge

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

func (b *Bridge) splitVideo(inputPath string) ([]string, error) {
	// 1. Get duration via ffprobe
	durCmd := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", inputPath)
	durOut, err := durCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %v", err)
	}

	var duration float64
	fmt.Sscanf(string(durOut), "%f", &duration)

	if duration <= 31.0 { // Allow 1s buffer for 30s limit
		return []string{inputPath}, nil
	}

	b.logInfo("Video is long (%.1fs). Splitting into 30s chunks...", duration)

	var chunks []string
	base := filepath.Base(inputPath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	for start := 0.0; start < duration; start += 30.0 {
		outPath := filepath.Join("tmp", fmt.Sprintf("%s_part_%d%s", name, len(chunks), ext))
		// ffmpeg -ss [start] -t 30 -i [input] -c copy [output]
		splitCmd := exec.Command("ffmpeg", "-ss", fmt.Sprintf("%.1f", start), "-t", "30", "-i", inputPath, "-c", "copy", "-y", outPath)
		if err := splitCmd.Run(); err != nil {
			b.logInfo("Split failed at %.1f: %v. Continuing...", start, err)
			continue
		}
		chunks = append(chunks, outPath)
	}

	return chunks, nil
}
