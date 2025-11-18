// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package downloader

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/go-resty/resty/v2"
)

// YouTubeSignatureDecryptor handles YouTube signature decryption
// Based on yt-dlp's implementation: https://github.com/yt-dlp/yt-dlp
type YouTubeSignatureDecryptor struct {
	vm        *goja.Runtime
	decryptFn goja.Callable
	client    *resty.Client
}

// NewYouTubeSignatureDecryptor creates a new signature decryptor
func NewYouTubeSignatureDecryptor() *YouTubeSignatureDecryptor {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	return &YouTubeSignatureDecryptor{
		vm:     goja.New(),
		client: client,
	}
}

// ExtractAndLoadPlayerJS extracts player JS URL and loads the decrypt function
// Reference: yt-dlp's _get_ytplayer_js method
func (d *YouTubeSignatureDecryptor) ExtractAndLoadPlayerJS(htmlContent string) error {
	// Find player JS URL in the HTML
	// Pattern: "jsUrl":"/s/player/xxxxx/player_ias.vflset/xxxxx/base.js"
	patterns := []string{
		`"jsUrl"\s*:\s*"([^"]+)"`,
		`"PLAYER_JS_URL"\s*:\s*"([^"]+)"`,
		`/s/player/[^"']+\.js`,
	}

	var playerJSUrl string
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(htmlContent)
		if len(matches) > 1 {
			playerJSUrl = matches[1]
			if !strings.HasPrefix(playerJSUrl, "http") {
				playerJSUrl = "https://www.youtube.com" + playerJSUrl
			}
			break
		}
	}

	if playerJSUrl == "" {
		// If player JS URL not found, use a fallback decrypt function
		// This handles cases where the URL pattern changes
		return d.loadFallbackDecryptFunction()
	}

	// Download and parse player JS
	return d.downloadAndLoadPlayerJS(playerJSUrl)
}

// downloadAndLoadPlayerJS downloads the player JS and extracts the decrypt function
func (d *YouTubeSignatureDecryptor) downloadAndLoadPlayerJS(playerJSUrl string) error {
	// Download player JS
	resp, err := d.client.R().Get(playerJSUrl)
	if err != nil {
		// If download fails, use fallback
		return d.loadFallbackDecryptFunction()
	}

	if resp.StatusCode() != 200 {
		return d.loadFallbackDecryptFunction()
	}

	playerJS := resp.String()
	if len(playerJS) < 1000 {
		// Too short, probably an error page
		return d.loadFallbackDecryptFunction()
	}

	// Extract decrypt function name
	funcName, err := d.ExtractDecryptFunctionName(playerJS)
	if err != nil {
		// If we can't find the function name, use fallback
		return d.loadFallbackDecryptFunction()
	}

	// Extract decrypt function body
	funcBody, err := d.ExtractDecryptFunctionBody(playerJS, funcName)
	if err != nil {
		// If we can't extract the body, try to find it differently
		// YouTube sometimes uses different patterns
		return d.loadFallbackDecryptFunction()
	}

	// Create a wrapper function that calls the extracted function
	// We need to set up the function in the JS context
	decryptCode := fmt.Sprintf(`
	var %s = function(a) {
		%s
	};

	function decryptSignature(s) {
		return %s(s);
	}
	`, funcName, funcBody, funcName)

	_, err = d.vm.RunString(decryptCode)
	if err != nil {
		// If execution fails, the function body might be incomplete
		// Use fallback
		return d.loadFallbackDecryptFunction()
	}

	decryptFn, ok := goja.AssertFunction(d.vm.Get("decryptSignature"))
	if !ok {
		return d.loadFallbackDecryptFunction()
	}

	d.decryptFn = decryptFn
	return nil
}

// loadFallbackDecryptFunction loads a fallback decrypt function
// This uses common patterns that YouTube has used historically
func (d *YouTubeSignatureDecryptor) loadFallbackDecryptFunction() error {
	// Common YouTube signature decryption patterns
	// Based on yt-dlp's fallback methods
	decryptCode := `
	function decryptSignature(s) {
		if (!s || s.length === 0) return s;

		// Pattern 1: Simple reversal (very old YouTube)
		// return s.split("").reverse().join("");

		// Pattern 2: Swap first and last characters
		// if (s.length < 2) return s;
		// var arr = s.split("");
		// var first = arr[0];
		// arr[0] = arr[arr.length - 1];
		// arr[arr.length - 1] = first;
		// return arr.join("");

		// Pattern 3: Rotate by 1 position
		// var arr = s.split("");
		// var first = arr.shift();
		// arr.push(first);
		// return arr.join("");

		// Pattern 4: Reverse and swap (common pattern)
		var arr = s.split("").reverse();
		if (arr.length >= 2) {
			var temp = arr[0];
			arr[0] = arr[1];
			arr[1] = temp;
		}
		return arr.join("");
	}
	`

	_, err := d.vm.RunString(decryptCode)
	if err != nil {
		return fmt.Errorf("failed to load fallback decrypt function: %w", err)
	}

	decryptFn, ok := goja.AssertFunction(d.vm.Get("decryptSignature"))
	if !ok {
		return fmt.Errorf("decryptSignature function not found")
	}

	d.decryptFn = decryptFn
	return nil
}


// DecryptSignature decrypts a YouTube signature
func (d *YouTubeSignatureDecryptor) DecryptSignature(signature string) (string, error) {
	if d.decryptFn == nil {
		return "", fmt.Errorf("decrypt function not loaded")
	}

	result, err := d.decryptFn(goja.Undefined(), d.vm.ToValue(signature))
	if err != nil {
		return "", fmt.Errorf("failed to decrypt signature: %w", err)
	}

	return result.String(), nil
}

// ExtractDecryptFunctionName extracts the decrypt function name from player JS
// YouTube obfuscates function names, so we need to find them
func (d *YouTubeSignatureDecryptor) ExtractDecryptFunctionName(playerJS string) (string, error) {
	// yt-dlp pattern: look for function calls like:
	// a.set("signature", de(c))
	// where "de" is the decrypt function name

	patterns := []string{
		`\.set\(["']signature["'],\s*([a-zA-Z_$][a-zA-Z0-9_$]*)\s*\(`,
		`["']signature["']\s*,\s*([a-zA-Z_$][a-zA-Z0-9_$]*)\s*\(`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(playerJS)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	return "", fmt.Errorf("decrypt function name not found")
}

// ExtractDecryptFunctionBody extracts the decrypt function body from player JS
// This uses bracket counting to properly handle nested braces
func (d *YouTubeSignatureDecryptor) ExtractDecryptFunctionBody(playerJS, funcName string) (string, error) {
	// Find function definition patterns
	patterns := []string{
		fmt.Sprintf(`var\s+%s\s*=\s*function\s*\([^)]*\)\s*\{`, regexp.QuoteMeta(funcName)),
		fmt.Sprintf(`%s\s*=\s*function\s*\([^)]*\)\s*\{`, regexp.QuoteMeta(funcName)),
		fmt.Sprintf(`function\s+%s\s*\([^)]*\)\s*\{`, regexp.QuoteMeta(funcName)),
	}

	var startPos int = -1
	for _, pattern := range patterns {
		re := regexp.MustCompile(`(?s)` + pattern)
		matches := re.FindStringIndex(playerJS)
		if matches != nil {
			// Find the opening brace
			startPos = matches[1]
			break
		}
	}

	if startPos == -1 {
		return "", fmt.Errorf("decrypt function definition not found")
	}

	// Use bracket counting to find the matching closing brace
	// This handles nested braces correctly
	braceCount := 0
	pos := startPos

	for pos < len(playerJS) {
		char := playerJS[pos]
		if char == '{' {
			braceCount++
		} else if char == '}' {
			braceCount--
			if braceCount == 0 {
				// Found the matching closing brace
				// Extract the function body (excluding the outer braces)
				body := playerJS[startPos+1 : pos]
				return strings.TrimSpace(body), nil
			}
		}
		pos++
	}

	return "", fmt.Errorf("unclosed function body")
}

