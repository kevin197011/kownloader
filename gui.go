// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"kownloader/internal/downloader"
	"kownloader/internal/logger"
	"kownloader/internal/parser"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// runGUI starts the GUI application
func runGUI() {
	// Enable debug logging for GUI mode (can be controlled via environment variable)
	if os.Getenv("KOWNLOADER_DEBUG") == "1" || os.Getenv("KOWNLOADER_DEBUG") == "true" {
		logger.SetDebug(true)
		logger.Debug("Debug logging enabled for GUI mode")
	}

	myApp := app.NewWithID("com.kownloader.app")

	// Set application icon
	setAppIcon(myApp)

	myWindow := myApp.NewWindow("Kownloader - 视频下载工具")
	myWindow.Resize(fyne.NewSize(750, 650))
	myWindow.CenterOnScreen()

	// Title section with emoji and styling
	titleLabel := widget.NewLabel("🎬 Kownloader")
	titleLabel.Alignment = fyne.TextAlignCenter
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	subtitleLabel := widget.NewLabel("支持 TikTok、抖音、YouTube、Bilibili 视频下载")
	subtitleLabel.Alignment = fyne.TextAlignCenter
	subtitleLabel.Importance = widget.LowImportance

	// URL input section - two lines height for better URL display
	urlEntry := widget.NewMultiLineEntry()
	urlEntry.SetPlaceHolder("请输入视频 URL\n例如: https://www.tiktok.com/@username/video/1234567890123456789")
	urlEntry.Wrapping = fyne.TextWrapWord
	// Set to 2 rows height
	urlEntry.SetMinRowsVisible(2)

	// Platform display with badge style - more compact
	platformLabel := widget.NewLabel("未检测")
	platformLabel.Alignment = fyne.TextAlignCenter
	platformLabel.Importance = widget.LowImportance

	// Use horizontal layout for platform info to save space
	platformContainer := container.NewHBox(
		widget.NewLabel("检测到的平台:"),
		platformLabel,
	)

	platformCard := widget.NewCard("🔍 平台识别", "", container.NewCenter(platformContainer))

	// Output directory section
	outputDir := getDefaultOutputDir()
	outputEntry := widget.NewEntry()
	outputEntry.SetText(outputDir)
	outputEntry.Disable() // Make it read-only, use button to change

	// Select output directory button with icon style
	selectDirBtn := widget.NewButtonWithIcon("选择目录", nil, func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, myWindow)
				return
			}
			if uri != nil {
				path := uri.Path()
				if path == "" {
					path = uri.String()
					if len(path) > 7 && path[:7] == "file://" {
						path = path[7:]
					}
				}
				outputDir = path
				outputEntry.SetText(outputDir)
			}
		}, myWindow)
	})
	selectDirBtn.Importance = widget.MediumImportance

	// Status section with better visual feedback
	statusLabel := widget.NewLabel("就绪")
	statusLabel.Alignment = fyne.TextAlignCenter
	statusLabel.Wrapping = fyne.TextWrapWord

	// Progress bar with better styling
	progressBar := widget.NewProgressBar()
	progressBar.Hide()
	progressBar.TextFormatter = func() string {
		if progressBar.Value == 0 {
			return ""
		}
		return fmt.Sprintf("%.0f%%", progressBar.Value*100)
	}

	// Download button with primary importance
	var downloadBtn *widget.Button
	downloadBtn = widget.NewButton("⬇️ 开始下载", func() {
		url := urlEntry.Text
		if url == "" {
			dialog.ShowInformation("提示", "请输入视频 URL", myWindow)
			return
		}

		// Detect platform
		platform, err := parser.DetectPlatform(url)
		if err != nil {
			dialog.ShowError(fmt.Errorf("无法识别平台: %v", err), myWindow)
			return
		}

		// Format platform name with emoji
		platformName := string(platform)
		switch platform {
		case parser.PlatformTikTok:
			platformName = "🎵 TikTok"
		case parser.PlatformDouyin:
			platformName = "🎵 抖音"
		case parser.PlatformYouTube:
			platformName = "▶️ YouTube"
		case parser.PlatformBilibili:
			platformName = "📺 Bilibili"
		}
		platformLabel.SetText(platformName)
		platformLabel.Importance = widget.HighImportance

		// Disable download button during download
		downloadBtn.Disable()
		downloadBtn.SetText("下载中...")
		progressBar.Show()
		progressBar.SetValue(0)
		statusLabel.SetText("🔄 正在检测平台...")

		// Capture variables for goroutine
		currentURL := url
		currentOutputDir := outputDir
		currentPlatform := platform

		// Run download in goroutine to avoid blocking UI
		go func() {
			defer func() {
				// All UI updates must be done in main thread
				fyne.Do(func() {
					downloadBtn.Enable()
					downloadBtn.SetText("⬇️ 开始下载")
					progressBar.Hide()
					progressBar.SetValue(0)
				})
			}()

			// Create downloader
			logger.Debugf("Creating downloader for platform: %s", currentPlatform)
			dl, err := downloader.New(currentPlatform)
			if err != nil {
				logger.Errorf("Failed to create downloader: %v", err)
				fyne.Do(func() {
					statusLabel.SetText(fmt.Sprintf("❌ 错误: %v", err))
					dialog.ShowError(err, myWindow)
				})
				return
			}

			fyne.Do(func() {
				progressBar.SetValue(0.3)
				statusLabel.SetText("📥 正在获取视频信息...")
			})

			// Download video
			logger.Debugf("Starting download: URL=%s, OutputDir=%s", currentURL, currentOutputDir)
			filename, err := dl.Download(currentURL, currentOutputDir)
			if err != nil {
				logger.Errorf("Download failed: %v", err)
				fyne.Do(func() {
					statusLabel.SetText(fmt.Sprintf("❌ 下载失败: %v", err))
					dialog.ShowError(fmt.Errorf("下载失败: %v", err), myWindow)
				})
				return
			}

			logger.Infof("Download successful: %s", filename)

			fyne.Do(func() {
				progressBar.SetValue(1.0)
				statusLabel.SetText(fmt.Sprintf("✅ 下载成功: %s", filepath.Base(filename)))
				dialog.ShowInformation("成功", fmt.Sprintf("视频已下载到:\n%s", filename), myWindow)
			})
		}()
	})
	downloadBtn.Importance = widget.HighImportance

	// Auto-detect platform when URL changes
	urlEntry.OnChanged = func(text string) {
		if text == "" {
			platformLabel.SetText("未检测")
			platformLabel.Importance = widget.LowImportance
			return
		}

		platform, err := parser.DetectPlatform(text)
		if err != nil {
			platformLabel.SetText("无法识别")
			platformLabel.Importance = widget.LowImportance
			return
		}

		// Format platform name with emoji
		platformName := string(platform)
		switch platform {
		case parser.PlatformTikTok:
			platformName = "🎵 TikTok"
		case parser.PlatformDouyin:
			platformName = "🎵 抖音"
		case parser.PlatformYouTube:
			platformName = "▶️ YouTube"
		case parser.PlatformBilibili:
			platformName = "📺 Bilibili"
		}
		platformLabel.SetText(platformName)
		platformLabel.Importance = widget.MediumImportance
	}

	// Create main layout with better spacing and organization
	urlCard := widget.NewCard("📎 视频链接", "粘贴视频 URL 到下方输入框", urlEntry)

	outputCard := widget.NewCard("📁 输出设置", "选择视频保存位置", container.NewBorder(
		nil, nil, nil, selectDirBtn,
		outputEntry,
	))

	statusCard := widget.NewCard("📊 状态", "", container.NewVBox(
		statusLabel,
		progressBar,
	))

	// Title section container - more compact
	titleContainer := container.NewVBox(
		titleLabel,
		subtitleLabel,
	)

	// Main content with optimized spacing - no scroll, all visible
	mainContent := container.NewBorder(
		container.NewPadded(titleContainer), // Top: title
		container.NewVBox( // Bottom: download button and status
			widget.NewSeparator(),
			container.NewCenter(downloadBtn),
			container.NewPadded(statusCard),
		),
		nil, // Left: none
		nil, // Right: none
		container.NewVBox( // Center: main content
			widget.NewSeparator(),
			container.NewPadded(urlCard),
			container.NewPadded(platformCard),
			container.NewPadded(outputCard),
		),
	)

	// Add padding around entire content, but no scroll
	paddedContent := container.NewPadded(mainContent)

	myWindow.SetContent(paddedContent)
	myWindow.ShowAndRun()
}

// getDefaultOutputDir returns the default output directory
func getDefaultOutputDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(homeDir, "Downloads", "kownloader")
}

// setAppIcon loads and sets the application icon
func setAppIcon(myApp fyne.App) {
	// Create embedded icon using SVG data
	// This ensures the icon is always available
	iconSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" width="256" height="256">
  <defs>
    <linearGradient id="bgGradient" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" style="stop-color:#667eea;stop-opacity:1" />
      <stop offset="100%" style="stop-color:#764ba2;stop-opacity:1" />
    </linearGradient>
    <linearGradient id="iconGradient" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" style="stop-color:#f093fb;stop-opacity:1" />
      <stop offset="100%" style="stop-color:#f5576c;stop-opacity:1" />
    </linearGradient>
  </defs>
  <circle cx="128" cy="128" r="120" fill="url(#bgGradient)" stroke="#fff" stroke-width="4"/>
  <path d="M 100 80 L 100 176 L 176 128 Z" fill="url(#iconGradient)" opacity="0.9"/>
  <g transform="translate(128, 180)">
    <line x1="0" y1="-20" x2="0" y2="20" stroke="#fff" stroke-width="8" stroke-linecap="round"/>
    <path d="M -8 12 L 0 20 L 8 12" fill="none" stroke="#fff" stroke-width="8" stroke-linecap="round" stroke-linejoin="round"/>
  </g>
  <circle cx="80" cy="60" r="6" fill="#fff" opacity="0.6"/>
  <circle cx="176" cy="60" r="6" fill="#fff" opacity="0.6"/>
  <circle cx="80" cy="196" r="6" fill="#fff" opacity="0.6"/>
  <circle cx="176" cy="196" r="6" fill="#fff" opacity="0.6"/>
</svg>`

	iconResource := fyne.NewStaticResource("icon.svg", []byte(iconSVG))
	myApp.SetIcon(iconResource)

	// Also try to load from file if it exists (for development)
	iconPath := filepath.Join("assets", "icon.svg")
	if _, err := os.Stat(iconPath); err == nil {
		if iconURI, err := storage.Child(storage.NewFileURI("."), iconPath); err == nil {
			if fileResource, err := storage.LoadResourceFromURI(iconURI); err == nil {
				myApp.SetIcon(fileResource)
			}
		}
	}
}
