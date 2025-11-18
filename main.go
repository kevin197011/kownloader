// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"flag"
	"fmt"
	"os"

	"kownloader/internal/downloader"
	"kownloader/internal/logger"
	"kownloader/internal/parser"
)

func main() {
	gui := flag.Bool("gui", false, "Launch GUI application")
	url := flag.String("url", "", "Video URL to download")
	output := flag.String("output", ".", "Output directory for downloaded videos")
	debug := flag.Bool("debug", false, "Enable debug logging")
	flag.Parse()

	// Enable debug logging if requested
	logger.SetDebug(*debug)
	if *debug {
		logger.Debug("Debug logging enabled")
	}

	// Launch GUI if requested
	if *gui {
		runGUI()
		return
	}

	// Command line mode
	if *url == "" {
		fmt.Println("Usage:")
		fmt.Println("  GUI mode: kownloader -gui")
		fmt.Println("  CLI mode: kownloader -url <video_url> [-output <output_dir>]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Parse URL to determine platform
	platform, err := parser.DetectPlatform(*url)
	if err != nil {
		logger.Fatalf("Failed to detect platform: %v", err)
	}

	logger.Infof("Detected platform: %s", platform)
	fmt.Printf("Detected platform: %s\n", platform)

	// Create downloader based on platform
	dl, err := downloader.New(platform)
	if err != nil {
		logger.Fatalf("Failed to create downloader: %v", err)
	}

	// Download video
	logger.Debug("Starting video download...")
	filename, err := dl.Download(*url, *output)
	if err != nil {
		logger.Errorf("Failed to download video: %v", err)
		logger.Fatalf("Failed to download video: %v", err)
	}

	logger.Infof("Video downloaded successfully: %s", filename)
	fmt.Printf("Video downloaded successfully: %s\n", filename)
}
