// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package downloader

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"kownloader/internal/logger"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-resty/resty/v2"
)

// YouTubeDownloader handles YouTube video downloads
type YouTubeDownloader struct {
	client       *resty.Client
	sigDecryptor *YouTubeSignatureDecryptor
}

// NewYouTubeDownloader creates a new YouTube downloader instance
// Header settings based on yt-dlp implementation: https://github.com/yt-dlp/yt-dlp
func NewYouTubeDownloader() *YouTubeDownloader {
	client := resty.New()
	client.SetTimeout(60 * time.Second)

	// Set comprehensive browser-like headers based on yt-dlp's implementation
	// Reference: yt-dlp's YouTube extractor headers
	client.SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	client.SetHeader("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	client.SetHeader("Accept-Language", "en-US,en;q=0.9")
	// Only request gzip and deflate - resty handles these automatically
	// Brotli (br) and zstd are not automatically handled by resty
	client.SetHeader("Accept-Encoding", "gzip, deflate")
	client.SetHeader("Referer", "https://www.youtube.com/")
	client.SetHeader("Origin", "https://www.youtube.com")
	client.SetHeader("Sec-Fetch-Dest", "document")
	client.SetHeader("Sec-Fetch-Mode", "navigate")
	client.SetHeader("Sec-Fetch-Site", "same-origin")
	client.SetHeader("Sec-Fetch-User", "?1")
	client.SetHeader("Upgrade-Insecure-Requests", "1")
	client.SetHeader("sec-ch-ua", `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`)
	client.SetHeader("sec-ch-ua-mobile", "?0")
	client.SetHeader("sec-ch-ua-platform", `"macOS"`)
	client.SetHeader("sec-ch-ua-platform-version", `"14.5.0"`)
	client.SetHeader("sec-ch-ua-arch", `"x86"`)
	client.SetHeader("sec-ch-ua-bitness", `"64"`)
	client.SetHeader("sec-ch-ua-model", `""`)
	client.SetHeader("sec-ch-ua-full-version-list", `"Google Chrome";v="131.0.6778.85", "Chromium";v="131.0.6778.85", "Not_A Brand";v="24.0.0.0"`)

	// YouTube-specific headers (based on yt-dlp)
	client.SetHeader("X-YouTube-Client-Name", "1")
	client.SetHeader("X-YouTube-Client-Version", "2.0")

	// Enable automatic cookie handling
	jar, _ := cookiejar.New(nil)
	client.SetCookieJar(jar)

	// Enable redirect following
	client.SetRedirectPolicy(resty.FlexibleRedirectPolicy(15))

	return &YouTubeDownloader{
		client:       client,
		sigDecryptor: NewYouTubeSignatureDecryptor(),
	}
}

// Download downloads a YouTube video
func (d *YouTubeDownloader) Download(videoURL string, outputDir string) (string, error) {
	// Extract video ID from URL
	videoID, err := d.extractVideoID(videoURL)
	if err != nil {
		return "", fmt.Errorf("failed to extract video ID: %w", err)
	}

	// Get video information and download URL
	downloadURL, title, err := d.getVideoInfo(videoURL, videoID)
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

	// Download video - pass the original video URL as referer
	if err := d.downloadFile(downloadURL, filepath, videoURL); err != nil {
		return "", fmt.Errorf("failed to download video: %w", err)
	}

	return filepath, nil
}

// extractVideoID extracts video ID from YouTube URL
func (d *YouTubeDownloader) extractVideoID(videoURL string) (string, error) {
	// YouTube URL patterns:
	// https://www.youtube.com/watch?v=VIDEO_ID
	// https://youtu.be/VIDEO_ID
	// https://www.youtube.com/embed/VIDEO_ID
	// https://www.youtube.com/v/VIDEO_ID
	// https://www.youtube.com/shorts/VIDEO_ID (YouTube Shorts)

	parsedURL, err := url.Parse(videoURL)
	if err != nil {
		return "", err
	}

	// Check for youtu.be short URL
	if strings.Contains(parsedURL.Host, "youtu.be") {
		videoID := strings.TrimPrefix(parsedURL.Path, "/")
		// Remove query parameters if present
		if idx := strings.Index(videoID, "?"); idx != -1 {
			videoID = videoID[:idx]
		}
		if videoID != "" {
			return videoID, nil
		}
	}

	// Check for watch?v= format
	if videoID := parsedURL.Query().Get("v"); videoID != "" {
		return videoID, nil
	}

	// Check for embed, v, or shorts format
	path := parsedURL.Path
	if strings.HasPrefix(path, "/embed/") {
		videoID := strings.TrimPrefix(path, "/embed/")
		// Remove query parameters if present
		if idx := strings.Index(videoID, "?"); idx != -1 {
			videoID = videoID[:idx]
		}
		if videoID != "" {
			return videoID, nil
		}
	}
	if strings.HasPrefix(path, "/v/") {
		videoID := strings.TrimPrefix(path, "/v/")
		// Remove query parameters if present
		if idx := strings.Index(videoID, "?"); idx != -1 {
			videoID = videoID[:idx]
		}
		if videoID != "" {
			return videoID, nil
		}
	}
	if strings.HasPrefix(path, "/shorts/") {
		videoID := strings.TrimPrefix(path, "/shorts/")
		// Remove query parameters if present
		if idx := strings.Index(videoID, "?"); idx != -1 {
			videoID = videoID[:idx]
		}
		if videoID != "" {
			return videoID, nil
		}
	}

	return "", fmt.Errorf("could not extract video ID from URL: %s", videoURL)
}

// getVideoInfo fetches video information and download URL
// Implementation based on yt-dlp: https://github.com/yt-dlp/yt-dlp
func (d *YouTubeDownloader) getVideoInfo(videoURL string, videoID string) (downloadURL, title string, err error) {
	// Construct the watch URL
	watchURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	// Step 1: Visit YouTube homepage to establish session and get cookies
	// This is important for YouTube to recognize us as a legitimate browser session
	logger.Debug("Establishing session with YouTube homepage...")
	homeResp, err := d.client.R().
		SetHeader("Sec-Fetch-Site", "none").
		Get("https://www.youtube.com/")
	if err != nil {
		logger.Warnf("Failed to visit YouTube homepage: %v (continuing anyway)", err)
	} else if homeResp != nil && homeResp.StatusCode() == http.StatusOK {
		logger.Debug("Session established, cookies are now in the jar")
	}

	// Step 2: Request the video page with proper headers
	// yt-dlp uses specific headers for video page requests
	logger.Debugf("Fetching video page: %s", watchURL)
	resp, err := d.client.R().
		SetHeader("Sec-Fetch-Site", "same-origin").
		SetHeader("Sec-Fetch-Mode", "navigate").
		SetHeader("Sec-Fetch-Dest", "document").
		Get(watchURL)
	if err != nil {
		logger.Errorf("Failed to fetch video page: %v", err)
		return "", "", fmt.Errorf("failed to fetch video page: %w", err)
	}

	logger.Debugf("Video page response status: %d, content length: %d", resp.StatusCode(), len(resp.Body()))

	if resp.StatusCode() != http.StatusOK {
		// Try to get more details about the error
		bodyPreview := ""
		if len(resp.Body()) > 0 {
			bodyStr := string(resp.Body())
			if len(bodyStr) > 500 {
				bodyPreview = bodyStr[:500]
			} else {
				bodyPreview = bodyStr
			}
		}
		logger.Errorf("Failed to fetch page: status %d, body preview: %s", resp.StatusCode(), bodyPreview)
		return "", "", fmt.Errorf("failed to fetch page: status %d, body preview: %s", resp.StatusCode(), bodyPreview)
	}

	// Check Content-Encoding header
	contentEncoding := resp.Header().Get("Content-Encoding")
	logger.Debugf("Response Content-Encoding: %s", contentEncoding)

	htmlContent := resp.String()

	// Check if content looks like compressed data (starts with binary data)
	// If the first few bytes are not printable ASCII, it's likely compressed
	if len(htmlContent) > 0 && (htmlContent[0] < 32 || htmlContent[0] > 126) && contentEncoding != "" {
		logger.Warnf("Content appears to be compressed but not properly decompressed. Content-Encoding: %s", contentEncoding)
		logger.Debug("Attempting to read raw body and check compression...")

		// Try to get the raw body
		bodyBytes := resp.Body()
		if len(bodyBytes) > 0 {
			logger.Debugf("Raw body length: %d, first 20 bytes: %x", len(bodyBytes), bodyBytes[:min(20, len(bodyBytes))])
		}
	}

	logger.DebugString("HTML content", htmlContent, 1000)

	// Try to extract and load player JS for signature decryption
	// This is done early so we can decrypt signatures if needed
	logger.Debug("Extracting player JS for signature decryption...")
	if err := d.sigDecryptor.ExtractAndLoadPlayerJS(htmlContent); err != nil {
		// Non-fatal: some videos don't need signature decryption
		logger.Warnf("Failed to extract/load player JS: %v (continuing anyway)", err)
	} else {
		logger.Debug("Player JS extracted and loaded successfully")
	}

	// Check if we got a valid HTML page
	// YouTube pages can have different structures, so we check multiple indicators
	hasHTML := strings.Contains(htmlContent, "<html") ||
		strings.Contains(htmlContent, "<!DOCTYPE") ||
		strings.Contains(htmlContent, "<!doctype")
	hasPlayerResponse := strings.Contains(htmlContent, "ytInitialPlayerResponse")
	hasInitialData := strings.Contains(htmlContent, "ytInitialData")
	hasYouTubeContent := strings.Contains(htmlContent, "youtube.com") ||
		strings.Contains(htmlContent, "ytimg.com") ||
		strings.Contains(htmlContent, "googlevideo.com")

	// If we have substantial content but none of the expected markers, it might still be valid
	// YouTube sometimes serves pages without these markers initially
	if !hasHTML && !hasPlayerResponse && !hasInitialData && !hasYouTubeContent {
		// Check if we got an error page or redirect
		if strings.Contains(htmlContent, "Sign in") || strings.Contains(htmlContent, "verify") {
			return "", "", fmt.Errorf("video may require login or age verification")
		}
		if strings.Contains(htmlContent, "This video is unavailable") {
			return "", "", fmt.Errorf("video is unavailable (may be private, deleted, or region-restricted)")
		}
		// If we have substantial content, try to proceed anyway
		// Sometimes YouTube serves content in different formats
		if len(htmlContent) < 1000 {
			return "", "", fmt.Errorf("invalid response: page too short (length: %d), may be an error page", len(htmlContent))
		}
		// For longer content, proceed with extraction attempt
	}

	// Extract title from HTML
	logger.Debug("Extracting video title...")
	title = d.extractTitle(htmlContent)
	logger.Debugf("Extracted title: %s", title)

	// Try to extract video URL from ytInitialPlayerResponse
	logger.Debug("Extracting video URL from ytInitialPlayerResponse...")
	downloadURL, err = d.extractVideoURLFromPlayerResponse(htmlContent)
	if err != nil {
		// Log the first error for debugging
		logger.Errorf("Failed to extract URL from playerResponse: %v", err)
		firstErr := err

		// Fallback: try to extract from other sources
		logger.Debug("Trying fallback: extract from page content...")
		downloadURL, err = d.extractVideoURLFromPage(htmlContent)
		if err != nil {
			logger.Errorf("Failed to extract URL from page: %v", err)
			// Provide detailed error information
			return "", "", fmt.Errorf("failed to extract video URL: playerResponse error: %v, page fallback error: %w", firstErr, err)
		}
		logger.Debug("Successfully extracted URL from page fallback")
	} else {
		logger.Debug("Successfully extracted URL from playerResponse")
	}

	if downloadURL == "" {
		logger.Error("Extracted video URL is empty")
		return "", "", fmt.Errorf("extracted video URL is empty")
	}

	logger.Debugf("Final video URL (length: %d): %s...", len(downloadURL), downloadURL[:min(100, len(downloadURL))])
	return downloadURL, title, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// extractTitle extracts video title from HTML
func (d *YouTubeDownloader) extractTitle(htmlContent string) string {
	// Try to find title in ytInitialPlayerResponse
	re := regexp.MustCompile(`"title":"([^"]+)"`)
	matches := re.FindStringSubmatch(htmlContent)
	if len(matches) > 1 {
		title := strings.ReplaceAll(matches[1], "\\u0026", "&")
		title = strings.ReplaceAll(title, "\\\"", "\"")
		if title != "" {
			return title
		}
	}

	// Try to find in meta tags
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err == nil {
		// Try og:title
		title, exists := doc.Find("meta[property='og:title']").Attr("content")
		if exists && title != "" {
			return title
		}

		// Try title tag
		title = doc.Find("title").Text()
		if title != "" {
			// Remove " - YouTube" suffix
			title = strings.TrimSuffix(title, " - YouTube")
			return title
		}
	}

	return ""
}

// extractVideoURLFromPlayerResponse extracts video URL from ytInitialPlayerResponse
// Implementation logic based on yt-dlp: https://github.com/yt-dlp/yt-dlp
func (d *YouTubeDownloader) extractVideoURLFromPlayerResponse(htmlContent string) (string, error) {
	// YouTube stores ytInitialPlayerResponse in a script tag
	// We need to find it and extract the JSON properly
	// Reference: yt-dlp's YouTube extractor implementation

	var jsonStr string
	var found bool

	// Method 1: Try to find in script tags (most reliable)
	// yt-dlp searches for ytInitialPlayerResponse in script tags
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err == nil {
		doc.Find("script").Each(func(i int, s *goquery.Selection) {
			if found {
				return
			}
			scriptContent := s.Text()

			// Look for ytInitialPlayerResponse assignment
			// yt-dlp pattern: var ytInitialPlayerResponse = {...};
			if strings.Contains(scriptContent, "ytInitialPlayerResponse") {
				// Try multiple patterns
				patterns := []string{
					`var ytInitialPlayerResponse\s*=\s*`,
					`ytInitialPlayerResponse\s*=\s*`,
					`"ytInitialPlayerResponse"\s*:\s*`,
				}

				for _, pattern := range patterns {
					re := regexp.MustCompile(pattern)
					matches := re.FindStringIndex(scriptContent)
					if len(matches) > 0 {
						startIdx := matches[1]
						// Find the opening brace
						for startIdx < len(scriptContent) && scriptContent[startIdx] != '{' {
							startIdx++
						}
						if startIdx < len(scriptContent) {
							// Now find the matching closing brace using bracket counting
							braceCount := 0
							endIdx := startIdx
							for i := startIdx; i < len(scriptContent); i++ {
								if scriptContent[i] == '{' {
									braceCount++
								} else if scriptContent[i] == '}' {
									braceCount--
									if braceCount == 0 {
										endIdx = i + 1
										break
									}
								}
							}
							if endIdx > startIdx {
								jsonStr = scriptContent[startIdx:endIdx]
								// Validate it looks like JSON
								if strings.HasPrefix(jsonStr, "{") && strings.HasSuffix(jsonStr, "}") {
									found = true
									return
								}
							}
						}
					}
				}
			}
		})
	}

	// Method 2: Fallback to regex patterns (for edge cases)
	// Try with multiline support
	if !found {
		// Try to find ytInitialPlayerResponse in the raw HTML
		// Use a more flexible pattern that handles multiline JSON
		patterns := []string{
			`var\s+ytInitialPlayerResponse\s*=\s*(\{.*?\});`,
			`ytInitialPlayerResponse\s*=\s*(\{.*?\});`,
			`"ytInitialPlayerResponse"\s*:\s*(\{.*?\})`,
		}

		for _, pattern := range patterns {
			re := regexp.MustCompile(`(?s)` + pattern) // (?s) enables dot to match newlines
			matches := re.FindStringSubmatch(htmlContent)
			if len(matches) >= 2 {
				potentialJSON := matches[1]
				// Validate it's a JSON object
				if strings.HasPrefix(potentialJSON, "{") && strings.HasSuffix(potentialJSON, "}") {
					// Count braces to ensure it's complete
					openBraces := strings.Count(potentialJSON, "{")
					closeBraces := strings.Count(potentialJSON, "}")
					if openBraces == closeBraces && openBraces > 0 {
						jsonStr = potentialJSON
						found = true
						break
					}
				}
			}
		}
	}

	// Method 3: Try to find in ytInitialData (alternative location)
	// Sometimes YouTube stores player response in ytInitialData.playerResponse
	if !found {
		// Look for ytInitialData which contains playerResponse
		re := regexp.MustCompile(`(?s)var ytInitialData\s*=\s*(\{.*?\});`)
		matches := re.FindStringSubmatch(htmlContent)
		if len(matches) >= 2 {
			initialDataStr := matches[1]
			// Try to extract playerResponse from ytInitialData
			playerRe := regexp.MustCompile(`(?s)"playerResponse"\s*:\s*(\{.*?\})`)
			playerMatches := playerRe.FindStringSubmatch(initialDataStr)
			if len(playerMatches) >= 2 {
				jsonStr = playerMatches[1]
				found = true
			}
		}
	}

	if !found || jsonStr == "" {
		// Check what we actually found in the page
		hasYtInitialPlayerResponse := strings.Contains(htmlContent, "ytInitialPlayerResponse")
		hasYtInitialData := strings.Contains(htmlContent, "ytInitialData")
		hasStreamingData := strings.Contains(htmlContent, "streamingData")
		hasGooglevideo := strings.Contains(htmlContent, "googlevideo.com")

		errMsg := fmt.Sprintf("ytInitialPlayerResponse not found in page (tried script tags, regex, and ytInitialData). Page contains: ytInitialPlayerResponse=%v, ytInitialData=%v, streamingData=%v, googlevideo=%v",
			hasYtInitialPlayerResponse, hasYtInitialData, hasStreamingData, hasGooglevideo)
		logger.Error(errMsg)
		return "", fmt.Errorf(errMsg)
	}

	logger.Debugf("Extracted ytInitialPlayerResponse JSON (length: %d)", len(jsonStr))

	// Clean up JSON string (remove potential trailing characters)
	jsonStr = strings.TrimSpace(jsonStr)
	// Remove trailing semicolon or comma if present
	jsonStr = strings.TrimSuffix(jsonStr, ";")
	jsonStr = strings.TrimSuffix(jsonStr, ",")

	// Parse JSON
	logger.Debug("Parsing player response JSON...")
	var playerResponse map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &playerResponse); err != nil {
		logger.Warnf("Failed to parse JSON (first attempt): %v, trying to fix...", err)
		// Try to fix common JSON issues
		// Replace single quotes with double quotes (if any)
		jsonStr = strings.ReplaceAll(jsonStr, `'`, `"`)
		// Try again
		if err2 := json.Unmarshal([]byte(jsonStr), &playerResponse); err2 != nil {
			logger.Errorf("Failed to parse player response JSON: %v (original: %v)", err2, err)
			return "", fmt.Errorf("failed to parse player response: %w (original: %w)", err2, err)
		}
		logger.Debug("JSON parsing succeeded after fixing")
	} else {
		logger.Debug("JSON parsing succeeded")
	}

	// Extract streaming data
	logger.Debug("Extracting streamingData from playerResponse...")
	streamingData, ok := playerResponse["streamingData"].(map[string]interface{})
	if !ok {
		// Check if videoDetails exists (for debugging)
		videoDetails, hasDetails := playerResponse["videoDetails"]
		detailsStr := "unknown"
		if hasDetails {
			detailsStr = fmt.Sprintf("present (%T)", videoDetails)
		}
		errMsg := fmt.Sprintf("streamingData not found in playerResponse (videoDetails: %s)", detailsStr)
		logger.Error(errMsg)
		logger.DebugJSON("Available keys in playerResponse", getMapKeys(playerResponse))
		return "", fmt.Errorf(errMsg)
	}
	logger.Debug("streamingData found")

	// yt-dlp logic: Try formats first (combined video+audio), then adaptiveFormats (separate streams)
	// Reference: https://github.com/yt-dlp/yt-dlp
	var formats []interface{}
	var hasFormats bool

	// Priority 1: Try formats (combined video+audio streams)
	if formatList, ok := streamingData["formats"].([]interface{}); ok && len(formatList) > 0 {
		formats = formatList
		hasFormats = true
	}

	// Priority 2: Try adaptiveFormats (separate video and audio streams)
	// For adaptiveFormats, we need to find the best video stream
	if !hasFormats {
		if adaptiveFormats, ok := streamingData["adaptiveFormats"].([]interface{}); ok && len(adaptiveFormats) > 0 {
			formats = adaptiveFormats
			hasFormats = true
		}
	}

	if !hasFormats || len(formats) == 0 {
		// Provide more debugging information
		hasFormatsField := streamingData["formats"] != nil
		hasAdaptiveFormatsField := streamingData["adaptiveFormats"] != nil
		errMsg := fmt.Sprintf("no video formats found in streamingData (has formats field: %v, has adaptiveFormats field: %v)", hasFormatsField, hasAdaptiveFormatsField)
		logger.Error(errMsg)
		logger.DebugJSON("Available keys in streamingData", getMapKeys(streamingData))
		return "", fmt.Errorf(errMsg)
	}

	logger.Debugf("Found %d formats to process", len(formats))

	// yt-dlp format selection logic:
	// 1. Prefer formats with both video and audio (from formats array)
	// 2. For adaptiveFormats, prefer video streams with:
	//    - MP4 container
	//    - Highest quality/resolution
	//    - Best codec (vp9, avc1, etc.)

	var bestFormat map[string]interface{}
	var bestScore float64

	for _, format := range formats {
		f, ok := format.(map[string]interface{})
		if !ok {
			continue
		}

		// Check if it's a video format (or combined format)
		mimeType, _ := f["mimeType"].(string)
		if mimeType == "" {
			continue
		}

		// Skip audio-only formats
		if strings.Contains(mimeType, "audio") && !strings.Contains(mimeType, "video") {
			continue
		}

		// Calculate score for this format
		score := 0.0

		// Prefer MP4 container
		if strings.Contains(mimeType, "mp4") {
			score += 1000.0
		} else if strings.Contains(mimeType, "webm") {
			score += 500.0
		}

		// Prefer video codecs
		if strings.Contains(mimeType, "avc1") || strings.Contains(mimeType, "h264") {
			score += 100.0
		} else if strings.Contains(mimeType, "vp9") {
			score += 80.0
		} else if strings.Contains(mimeType, "vp8") {
			score += 50.0
		}

		// Prefer higher quality/resolution
		if height, ok := f["height"].(float64); ok {
			score += height // Higher resolution = higher score
		} else if width, ok := f["width"].(float64); ok {
			score += width * 0.5625 // Approximate height from width (16:9)
		}

		// Prefer formats with both video and audio (from formats array)
		if hasAudio, ok := f["audioChannels"].(float64); ok && hasAudio > 0 {
			score += 200.0
		}

		// Prefer higher bitrate
		if bitrate, ok := f["bitrate"].(float64); ok {
			score += bitrate / 10000.0
		}

		// Check if format has URL (not just signatureCipher)
		if url, ok := f["url"].(string); ok && url != "" {
			score += 50.0 // Prefer formats with direct URL
		}

		if score > bestScore {
			bestFormat = f
			bestScore = score
		}
	}

	if bestFormat == nil {
		// Fallback: use first available format
		if len(formats) > 0 {
			if f, ok := formats[0].(map[string]interface{}); ok {
				bestFormat = f
			}
		}
		if bestFormat == nil {
			return "", fmt.Errorf("no valid video format found")
		}
	}

	// Extract video URL following yt-dlp logic
	// Reference: https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/youtube.py
	videoURL, ok := bestFormat["url"].(string)

	// If no direct URL, try signatureCipher (encrypted videos)
	if !ok || videoURL == "" {
		// yt-dlp handles signatureCipher by:
		// 1. Extracting the base URL from signatureCipher
		// 2. Decrypting the signature using YouTube's JS player
		// 3. Appending the decrypted signature to the URL

		signatureCipher, ok := bestFormat["signatureCipher"].(string)
		if ok && signatureCipher != "" {
			// Parse signatureCipher (format: url=...&s=...&sp=...)
			params, err := url.ParseQuery(signatureCipher)
			if err == nil {
				videoURL = params.Get("url")
				signature := params.Get("s")
				sp := params.Get("sp") // Usually "sig" or "signature"

				// Decrypt signature using JavaScript engine
				// Reference: yt-dlp's signature decryption implementation
				if videoURL != "" && signature != "" {
					// Try to decrypt the signature
					decryptedSig, err := d.sigDecryptor.DecryptSignature(signature)
					if err != nil {
						// If decryption fails, try using the original signature
						// Some videos might work without decryption
						decryptedSig = signature
					}

					parsedURL, err := url.Parse(videoURL)
					if err == nil {
						if sp == "" {
							sp = "sig" // Default parameter name
						}
						q := parsedURL.Query()
						q.Set(sp, decryptedSig) // Use decrypted signature
						parsedURL.RawQuery = q.Encode()
						videoURL = parsedURL.String()
					}
				}
			}
		}

		// Try cipher field (older format, similar to signatureCipher)
		if videoURL == "" {
			if cipher, ok := bestFormat["cipher"].(string); ok && cipher != "" {
				params, err := url.ParseQuery(cipher)
				if err == nil {
					videoURL = params.Get("url")
				}
			}
		}
	}

	// Fallback: search all formats for any with a URL
	if videoURL == "" {
		for _, format := range formats {
			f, ok := format.(map[string]interface{})
			if !ok {
				continue
			}

			// Try direct URL first
			if url, ok := f["url"].(string); ok && url != "" {
				videoURL = url
				break
			}

			// Try signatureCipher
			if sigCipher, ok := f["signatureCipher"].(string); ok && sigCipher != "" {
				params, err := url.ParseQuery(sigCipher)
				if err == nil {
					if url := params.Get("url"); url != "" {
						videoURL = url
						break
					}
				}
			}
		}
	}

	if videoURL == "" {
		// Provide debugging information about what we found
		formatCount := len(formats)
		var formatTypes []string
		for i := 0; i < formatCount && i < 3; i++ {
			if f, ok := formats[i].(map[string]interface{}); ok {
				mimeType, _ := f["mimeType"].(string)
				hasURL := f["url"] != nil
				hasCipher := f["signatureCipher"] != nil
				formatTypes = append(formatTypes, fmt.Sprintf("mime=%s,url=%v,cipher=%v", mimeType, hasURL, hasCipher))
			}
		}
		errMsg := fmt.Sprintf("video URL not found in any format (checked %d formats, sample: %v)", formatCount, formatTypes)
		logger.Error(errMsg)
		logger.Debug("Checking all formats for debugging...")
		for i, format := range formats {
			if i >= 5 { // Only log first 5
				break
			}
			if f, ok := format.(map[string]interface{}); ok {
				logger.DebugJSON(fmt.Sprintf("Format %d", i), f)
			}
		}
		return "", fmt.Errorf(errMsg)
	}

	logger.Debugf("Selected video URL (length: %d)", len(videoURL))

	// Decode URL if needed
	if decoded, err := url.QueryUnescape(videoURL); err == nil {
		videoURL = decoded
	}

	return videoURL, nil
}

// extractVideoURLFromPage extracts video URL from page content (fallback method)
func (d *YouTubeDownloader) extractVideoURLFromPage(htmlContent string) (string, error) {
	// Try to find video URL in various patterns
	patterns := []string{
		`"url":"([^"]+\.googlevideo\.com[^"]+)"`,
		`"streamingUrl":"([^"]+)"`,
		`"hlsManifestUrl":"([^"]+)"`,
		`"url":"([^"]+)"`, // More general pattern
		`url=([^"&]+\.googlevideo\.com[^"&]+)`,
		`https://[^"]*googlevideo\.com[^"]+`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(htmlContent)
		if len(matches) > 1 {
			videoURL := strings.ReplaceAll(matches[1], "\\u0026", "&")
			videoURL = strings.ReplaceAll(videoURL, "\\/", "/")
			videoURL = strings.ReplaceAll(videoURL, "\\\"", "\"")
			// Decode URL encoding
			if decoded, err := url.QueryUnescape(videoURL); err == nil {
				videoURL = decoded
			}
			if strings.Contains(videoURL, "googlevideo.com") || strings.HasPrefix(videoURL, "http") {
				return videoURL, nil
			}
		}
	}

	// Try to find in script tags
	var foundURL string
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err == nil {
		doc.Find("script").Each(func(i int, s *goquery.Selection) {
			if foundURL != "" {
				return
			}
			scriptContent := s.Text()
			// Look for googlevideo.com URLs in scripts
			re := regexp.MustCompile(`https://[^"'\s]+googlevideo\.com[^"'\s]+`)
			matches := re.FindStringSubmatch(scriptContent)
			if len(matches) > 0 {
				videoURL := matches[0]
				if strings.Contains(videoURL, "videoplayback") {
					// This looks like a valid video URL
					foundURL = videoURL
				}
			}
		})
		if foundURL != "" {
			return foundURL, nil
		}
	}

	// Provide more debugging information
	hasGooglevideo := strings.Contains(htmlContent, "googlevideo.com")
	hasStreamingData := strings.Contains(htmlContent, "streamingData")
	hasPlayerResponse := strings.Contains(htmlContent, "playerResponse")

	errMsg := fmt.Sprintf("video URL not found in page (contains: googlevideo=%v, streamingData=%v, playerResponse=%v)",
		hasGooglevideo, hasStreamingData, hasPlayerResponse)
	logger.Error(errMsg)
	return "", fmt.Errorf(errMsg)
}

// getMapKeys returns the keys of a map as a slice of strings
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// sanitizeFilename sanitizes a string to be used as a filename
func (d *YouTubeDownloader) sanitizeFilename(name string) string {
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
// videoPageURL is the original YouTube video page URL, used as Referer
// Reference: yt-dlp's download implementation
func (d *YouTubeDownloader) downloadFile(downloadURL, filepath, videoPageURL string) error {
	logger.Debugf("Starting video download: %s", downloadURL[:min(200, len(downloadURL))])
	logger.Debugf("Using video page URL as Referer: %s", videoPageURL)

	// Parse URL
	parsedURL, err := url.Parse(downloadURL)
	if err != nil {
		return fmt.Errorf("failed to parse download URL: %w", err)
	}

	// Use the video page URL as Referer - this is critical for YouTube
	refererURL := videoPageURL
	if refererURL == "" {
		refererURL = "https://www.youtube.com/"
	}

	// Use standard net/http client to have better control over cookies
	// Get the underlying HTTP client from resty
	httpClient := d.client.GetClient()

	// Create request with proper headers
	// Reference: yt-dlp's download headers
	req, err := http.NewRequest("GET", parsedURL.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers exactly as yt-dlp does
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "identity") // Don't compress video downloads
	req.Header.Set("Referer", refererURL)         // Critical: Use actual video page URL
	req.Header.Set("Origin", "https://www.youtube.com")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("sec-ch-ua", `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)

	// CRITICAL: Manually add cookies from jar
	// googlevideo.com is a different domain, so we need to manually copy cookies
	// from youtube.com to the request
	if httpClient.Jar != nil {
		// Get cookies for YouTube domain
		youtubeURL, _ := url.Parse("https://www.youtube.com")
		cookies := httpClient.Jar.Cookies(youtubeURL)

		// Also try to get cookies for the googlevideo domain (if any)
		googlevideoURL, _ := url.Parse("https://googlevideo.com")
		cookies = append(cookies, httpClient.Jar.Cookies(googlevideoURL)...)

		// Add cookies to request header manually
		// This is necessary because googlevideo.com is a different domain
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}

		logger.Debugf("Manually added %d cookies to request", len(cookies))
		if len(cookies) > 0 {
			for i, cookie := range cookies {
				if i < 3 { // Only log first 3
					logger.Debugf("  Cookie: %s=%s...", cookie.Name, cookie.Value[:min(20, len(cookie.Value))])
				}
			}
		}
	} else {
		logger.Warn("HTTP client has no cookie jar!")
	}

	// Send request
	resp, err := httpClient.Do(req)
	if err != nil {
		logger.Errorf("Failed to request video: %v", err)
		return fmt.Errorf("failed to request video: %w", err)
	}
	defer resp.Body.Close()

	// Handle different status codes
	statusCode := resp.StatusCode
	logger.Debugf("Download response status: %d", statusCode)

	if statusCode != http.StatusOK && statusCode != http.StatusPartialContent {
		// Try to get error details
		bodyBytes := make([]byte, 1024)
		n, _ := resp.Body.Read(bodyBytes)
		errorDetail := string(bodyBytes[:n])

		// Log response headers for debugging
		logger.Debugf("Response headers: %+v", resp.Header)
		logger.Errorf("Download failed: status %d, response: %s", statusCode, errorDetail)

		// If 403, the issue might be:
		// 1. URL expired (check expire parameter in URL)
		// 2. Missing cookies
		// 3. IP rate limiting
		// 4. Signature validation failed

		// Check if URL has expire parameter
		expireParam := parsedURL.Query().Get("expire")
		if expireParam != "" {
			logger.Debugf("URL expire parameter: %s", expireParam)
			// Check if expired (expire is Unix timestamp)
			// This is just for logging, we can't fix expired URLs
		}

		// Log cookies that were in the request
		cookieHeader := req.Header.Get("Cookie")
		if cookieHeader != "" {
			logger.Debugf("Cookie header sent: %s...", cookieHeader[:min(200, len(cookieHeader))])
		} else {
			logger.Warn("No Cookie header was sent with the request!")
		}

		return fmt.Errorf("failed to download video: status %d, response: %s", statusCode, errorDetail)
	}

	// Get content length if available
	contentLength := resp.Header.Get("Content-Length")
	logger.Debugf("Content-Length: %s", contentLength)

	// Create file
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Stream response body to file
	logger.Debug("Streaming video data to file...")
	bytesWritten, err := io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	logger.Infof("Video downloaded successfully: %d bytes written to %s", bytesWritten, filepath)
	return nil
}
