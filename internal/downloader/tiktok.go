// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package downloader

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-resty/resty/v2"
)

// TikTokDownloader handles TikTok video downloads
type TikTokDownloader struct {
	client *resty.Client
}

// NewTikTokDownloader creates a new TikTok downloader instance
func NewTikTokDownloader() *TikTokDownloader {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	client.SetHeader("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	client.SetHeader("Accept-Language", "en-US,en;q=0.9")
	client.SetHeader("Referer", "https://www.tiktok.com/")

	return &TikTokDownloader{
		client: client,
	}
}

// Download downloads a TikTok video
func (d *TikTokDownloader) Download(videoURL string, outputDir string) (string, error) {
	// Extract video ID from URL
	videoID, err := d.extractVideoID(videoURL)
	if err != nil {
		return "", fmt.Errorf("failed to extract video ID: %w", err)
	}

	// Get video information and download URL
	downloadURL, title, err := d.getVideoInfo(videoURL)
	if err != nil {
		return "", fmt.Errorf("failed to get video info: %w", err)
	}

	// Sanitize title for filename
	filename := d.sanitizeFilename(title)
	if filename == "" {
		filename = videoID
	}
	filename = fmt.Sprintf("%s_%s.mp4", filename, videoID)

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	filepath := filepath.Join(outputDir, filename)

	// Download video
	if err := d.downloadFile(downloadURL, filepath); err != nil {
		return "", fmt.Errorf("failed to download video: %w", err)
	}

	return filepath, nil
}

// extractVideoID extracts video ID from TikTok URL
func (d *TikTokDownloader) extractVideoID(videoURL string) (string, error) {
	// TikTok URL patterns:
	// https://www.tiktok.com/@username/video/1234567890123456789
	// https://vm.tiktok.com/xxxxx/
	// https://tiktok.com/@username/video/1234567890123456789

	parsedURL, err := url.Parse(videoURL)
	if err != nil {
		return "", err
	}

	// Check if it's a short URL (vm.tiktok.com)
	if strings.Contains(parsedURL.Host, "vm.tiktok.com") {
		// Follow redirect to get full URL
		resp, err := http.Head(videoURL)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusMovedPermanently {
			location := resp.Header.Get("Location")
			if location != "" {
				return d.extractVideoID(location)
			}
		}
	}

	// Extract video ID from path
	path := parsedURL.Path
	re := regexp.MustCompile(`/video/(\d+)`)
	matches := re.FindStringSubmatch(path)
	if len(matches) > 1 {
		return matches[1], nil
	}

	return "", fmt.Errorf("could not extract video ID from URL: %s", videoURL)
}

// getVideoInfo fetches video information and download URL
func (d *TikTokDownloader) getVideoInfo(videoURL string) (downloadURL, title string, err error) {
	resp, err := d.client.R().Get(videoURL)
	if err != nil {
		return "", "", err
	}

	if resp.StatusCode() != http.StatusOK {
		return "", "", fmt.Errorf("failed to fetch page: status %d", resp.StatusCode())
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(resp.String()))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Try to find video URL in script tags
	var videoData string
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		scriptContent := s.Text()
		if strings.Contains(scriptContent, "playAddr") || strings.Contains(scriptContent, "videoData") {
			videoData = scriptContent
		}
	})

	// Extract video URL from JSON data
	downloadURL, err = d.extractVideoURLFromScript(videoData)
	if err != nil {
		// Fallback: try to find video URL in meta tags or other locations
		downloadURL, err = d.extractVideoURLFromPage(doc)
		if err != nil {
			return "", "", fmt.Errorf("failed to extract video URL: %w", err)
		}
	}

	// Extract title
	title = d.extractTitle(doc)

	return downloadURL, title, nil
}

// extractVideoURLFromScript extracts video URL from script tag content
func (d *TikTokDownloader) extractVideoURLFromScript(scriptContent string) (string, error) {
	// Look for playAddr or downloadAddr in JSON
	re := regexp.MustCompile(`"playAddr":\s*"([^"]+)"`)
	matches := re.FindStringSubmatch(scriptContent)
	if len(matches) > 1 {
		url := strings.ReplaceAll(matches[1], "\\u002F", "/")
		url = strings.ReplaceAll(url, "\\/", "/")
		return url, nil
	}

	// Try downloadAddr
	re = regexp.MustCompile(`"downloadAddr":\s*"([^"]+)"`)
	matches = re.FindStringSubmatch(scriptContent)
	if len(matches) > 1 {
		url := strings.ReplaceAll(matches[1], "\\u002F", "/")
		url = strings.ReplaceAll(url, "\\/", "/")
		return url, nil
	}

	// Try to find any video URL pattern
	re = regexp.MustCompile(`https?://[^"]*\.(mp4|mov|m3u8)[^"]*`)
	matches = re.FindStringSubmatch(scriptContent)
	if len(matches) > 0 {
		url := strings.ReplaceAll(matches[0], "\\u002F", "/")
		url = strings.ReplaceAll(url, "\\/", "/")
		return url, nil
	}

	return "", fmt.Errorf("video URL not found in script")
}

// extractVideoURLFromPage extracts video URL from page elements
func (d *TikTokDownloader) extractVideoURLFromPage(doc *goquery.Document) (string, error) {
	// Try to find video element
	videoSrc, exists := doc.Find("video source").Attr("src")
	if exists && videoSrc != "" {
		return videoSrc, nil
	}

	// Try video element directly
	videoSrc, exists = doc.Find("video").Attr("src")
	if exists && videoSrc != "" {
		return videoSrc, nil
	}

	return "", fmt.Errorf("video URL not found in page")
}

// extractTitle extracts video title from page
func (d *TikTokDownloader) extractTitle(doc *goquery.Document) string {
	// Try meta title
	title, exists := doc.Find("meta[property='og:title']").Attr("content")
	if exists && title != "" {
		return title
	}

	// Try title tag
	title = doc.Find("title").Text()
	if title != "" {
		return title
	}

	return ""
}

// sanitizeFilename sanitizes a string to be used as a filename
func (d *TikTokDownloader) sanitizeFilename(name string) string {
	// Remove invalid characters
	invalidChars := regexp.MustCompile(`[<>:"/\\|?*]`)
	name = invalidChars.ReplaceAllString(name, "_")

	// Limit length
	if len(name) > 100 {
		name = name[:100]
	}

	return strings.TrimSpace(name)
}

// downloadFile downloads a file from URL to local path
func (d *TikTokDownloader) downloadFile(downloadURL, filepath string) error {
	resp, err := d.client.R().Get(downloadURL)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("failed to download video: status %d", resp.StatusCode())
	}

	// Create file
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Write response body to file
	_, err = io.Copy(file, bytes.NewReader(resp.Body()))
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
