package downloader

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/kkdai/youtube/v2"
)

type Options struct {
	URL              string
	OutputDir        string
	Quality          string
	ProgressWriter   io.Writer
	ProgressInterval time.Duration
}

type Result struct {
	OutputPath string
	Quality    string
	Width      int
	Height     int
	Bitrate    int
}

func Download(opts Options) (Result, error) {
	if opts.URL == "" {
		return Result{}, fmt.Errorf("empty video URL")
	}

	if opts.OutputDir == "" {
		opts.OutputDir = "downloads"
	}
	if opts.Quality == "" {
		opts.Quality = "best"
	}
	if opts.ProgressInterval <= 0 {
		opts.ProgressInterval = 500 * time.Millisecond
	}

	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create output directory: %w", err)
	}

	client := youtube.Client{}

	video, err := client.GetVideo(opts.URL)
	if err != nil {
		return Result{}, fmt.Errorf("fetch video info: %w", err)
	}

	selectedFormat, err := selectVideoWithAudioFormat(video.Formats, opts.Quality)
	if err != nil {
		return Result{}, err
	}

	stream, streamSize, err := client.GetStream(video, selectedFormat)
	if err != nil {
		return Result{}, fmt.Errorf("open video stream: %w", err)
	}
	defer stream.Close()

	extension := detectExtension(selectedFormat.MimeType)
	filename := sanitizeFilename(video.Title)
	if filename == "" {
		filename = "ytb_video"
	}
	outputPath := filepath.Join(opts.OutputDir, filename+extension)

	file, err := os.Create(outputPath)
	if err != nil {
		return Result{}, fmt.Errorf("create output file: %w", err)
	}
	defer file.Close()

	writer := io.Writer(file)
	if opts.ProgressWriter != nil {
		writer = newProgressWriter(file, streamSize, opts.ProgressWriter, opts.ProgressInterval)
	}

	if _, err = io.Copy(writer, stream); err != nil {
		return Result{}, fmt.Errorf("write downloaded stream: %w", err)
	}

	if progress, ok := writer.(*progressWriter); ok {
		progress.finish()
	}

	return Result{
		OutputPath: outputPath,
		Quality:    displayQuality(selectedFormat),
		Width:      selectedFormat.Width,
		Height:     selectedFormat.Height,
		Bitrate:    selectedFormat.Bitrate,
	}, nil
}
