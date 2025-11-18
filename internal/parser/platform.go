// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package parser

import (
	"fmt"
	"net/url"
	"strings"
)

// Platform represents the video platform type
type Platform string

const (
	PlatformTikTok   Platform = "tiktok"
	PlatformDouyin   Platform = "douyin"
	PlatformYouTube  Platform = "youtube"
	PlatformBilibili Platform = "bilibili"
	PlatformUnknown  Platform = "unknown"
)

// DetectPlatform detects the video platform from a URL
func DetectPlatform(videoURL string) (Platform, error) {
	parsedURL, err := url.Parse(videoURL)
	if err != nil {
		return PlatformUnknown, fmt.Errorf("invalid URL: %w", err)
	}

	host := strings.ToLower(parsedURL.Host)
	host = strings.TrimPrefix(host, "www.")

	switch {
	case strings.Contains(host, "tiktok.com"):
		return PlatformTikTok, nil
	case strings.Contains(host, "douyin.com"):
		return PlatformDouyin, nil
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		return PlatformYouTube, nil
	case strings.Contains(host, "bilibili.com"):
		return PlatformBilibili, nil
	default:
		return PlatformUnknown, fmt.Errorf("unsupported platform: %s", host)
	}
}
