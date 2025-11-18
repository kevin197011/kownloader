// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package downloader

import (
	"fmt"

	"kownloader/internal/parser"
)

// Downloader interface for video downloading
type Downloader interface {
	Download(url string, outputDir string) (string, error)
}

// New creates a new downloader based on the platform
func New(platform parser.Platform) (Downloader, error) {
	switch platform {
	case parser.PlatformTikTok:
		return NewTikTokDownloader(), nil
	case parser.PlatformDouyin:
		return nil, fmt.Errorf("douyin downloader not implemented yet")
	case parser.PlatformYouTube:
		return nil, fmt.Errorf("youtube downloader not implemented yet")
	case parser.PlatformBilibili:
		return nil, fmt.Errorf("bilibili downloader not implemented yet")
	default:
		return nil, fmt.Errorf("unknown platform: %s", platform)
	}
}

