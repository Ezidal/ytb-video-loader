package downloader

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kkdai/youtube/v2"
)

func selectVideoWithAudioFormat(formats youtube.FormatList, quality string) (*youtube.Format, error) {
	candidates := make(youtube.FormatList, 0, len(formats))
	for _, format := range formats {
		hasAudio := format.AudioChannels > 0
		// "tiny" quality labels can appear on audio-only formats, so rely on MIME type.
		hasVideo := strings.HasPrefix(format.MimeType, "video/")
		if hasAudio && hasVideo {
			candidates = append(candidates, format)
		}
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no downloadable formats with both video and audio found")
	}

	sort.Slice(candidates, func(i, j int) bool {
		left := candidates[i]
		right := candidates[j]

		leftPixels := left.Width * left.Height
		rightPixels := right.Width * right.Height
		if leftPixels != rightPixels {
			return leftPixels > rightPixels
		}

		return left.Bitrate > right.Bitrate
	})

	requested := strings.ToLower(strings.TrimSpace(quality))
	switch requested {
	case "", "best":
		return &candidates[0], nil
	case "worst":
		return &candidates[len(candidates)-1], nil
	}

	targetHeight, ok := parseQualityHeight(requested)
	if !ok {
		return nil, fmt.Errorf("unsupported quality %q, use best, worst, 720p, 1080p, ...", quality)
	}

	var fallback *youtube.Format
	for i := range candidates {
		current := &candidates[i]
		if current.Height == 0 {
			continue
		}
		if current.Height <= targetHeight {
			return current, nil
		}
		if fallback == nil {
			fallback = current
		}
	}

	if fallback != nil {
		return fallback, nil
	}

	return &candidates[0], nil
}

func parseQualityHeight(value string) (int, bool) {
	value = strings.TrimSuffix(value, "p")
	height := 0
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		height = height*10 + int(ch-'0')
	}
	return height, height > 0
}

func displayQuality(format *youtube.Format) string {
	if format == nil {
		return "unknown"
	}
	if format.QualityLabel != "" {
		return format.QualityLabel
	}
	if format.Height > 0 {
		return fmt.Sprintf("%dp", format.Height)
	}
	return "unknown"
}
