package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"ytb-video-loader/internal/downloader"
)

func main() {
	urlFlag := flag.String("url", "", "YTB URL to download")
	outDirFlag := flag.String("out", "downloads", "Directory for downloaded files")
	qualityFlag := flag.String("quality", "best", "Video quality: best, worst, 720p, 1080p, ...")
	flag.Parse()

	videoURL := strings.TrimSpace(*urlFlag)
	if videoURL == "" && flag.NArg() > 0 {
		videoURL = strings.TrimSpace(flag.Arg(0))
	}

	if videoURL == "" {
		fmt.Println("Usage: go run ./cmd -url <ytb-url> [-out downloads] [-quality best|worst|720p|1080p]")
		fmt.Println("   or: go run ./cmd <ytb-url>")
		os.Exit(1)
	}

	result, err := downloader.Download(downloader.Options{
		URL:              videoURL,
		OutputDir:        *outDirFlag,
		Quality:          *qualityFlag,
		ProgressWriter:   os.Stderr,
		ProgressInterval: 500 * time.Millisecond,
	})
	if err != nil {
		exitWithError(err)
	}

	fmt.Printf(
		"Selected format: %s (%dx%d), bitrate %d\n",
		result.Quality,
		result.Width,
		result.Height,
		result.Bitrate,
	)
	fmt.Printf("Downloaded: %s\n", result.OutputPath)
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
