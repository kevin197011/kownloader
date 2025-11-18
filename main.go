// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"kownloader/internal/downloader"
	"kownloader/internal/parser"
)

func main() {
	gui := flag.Bool("gui", false, "Launch GUI application")
	url := flag.String("url", "", "Video URL to download")
	output := flag.String("output", ".", "Output directory for downloaded videos")
	flag.Parse()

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
		log.Fatalf("Failed to detect platform: %v", err)
	}

	fmt.Printf("Detected platform: %s\n", platform)

	// Create downloader based on platform
	dl, err := downloader.New(platform)
	if err != nil {
		log.Fatalf("Failed to create downloader: %v", err)
	}

	// Download video
	filename, err := dl.Download(*url, *output)
	if err != nil {
		log.Fatalf("Failed to download video: %v", err)
	}

	fmt.Printf("Video downloaded successfully: %s\n", filename)
}

