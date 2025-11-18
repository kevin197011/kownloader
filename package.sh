#!/bin/bash
# Copyright (c) 2025 kk
# This software is released under the MIT License.

# Package script for macOS

set -e

echo "Building Kownloader for macOS..."

# Build the application
echo "Step 1: Building binary..."
go build -o kownloader

# Check if fyne tool is available
if command -v fyne &> /dev/null; then
    echo "Step 2: Packaging as .app bundle..."
    fyne package -os darwin -icon assets/icon.svg -name Kownloader
    echo "✅ Kownloader.app created successfully!"
    echo "You can now run it by double-clicking Kownloader.app"
elif [ -f "$(go env GOPATH)/bin/fyne" ]; then
    echo "Step 2: Packaging as .app bundle..."
    "$(go env GOPATH)/bin/fyne" package -os darwin -icon assets/icon.svg -name Kownloader
    echo "✅ Kownloader.app created successfully!"
    echo "You can now run it by double-clicking Kownloader.app"
else
    echo "⚠️  fyne tool not found. Installing..."
    go install fyne.io/fyne/v2/cmd/fyne@latest

    if [ -f "$(go env GOPATH)/bin/fyne" ]; then
        echo "Step 2: Packaging as .app bundle..."
        "$(go env GOPATH)/bin/fyne" package -os darwin -icon assets/icon.svg -name Kownloader
        echo "✅ Kownloader.app created successfully!"
        echo "You can now run it by double-clicking Kownloader.app"
    else
        echo "❌ Failed to install fyne tool"
        echo "Please install manually: go install fyne.io/fyne/v2/cmd/fyne@latest"
        exit 1
    fi
fi

