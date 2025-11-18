# 构建说明

## macOS Dock 图标显示问题

在 macOS 上，要让 Dock 正确显示应用图标，需要将应用打包成 `.app` bundle。

### 方法 1: 使用 fyne package（推荐）

1. 安装 fyne 工具：
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
```

2. 确保 fyne 在 PATH 中，或使用完整路径：
```bash
# 检查 fyne 是否在 PATH 中
which fyne

# 如果不在，添加到 PATH 或使用完整路径
export PATH=$PATH:$(go env GOPATH)/bin
```

3. 打包应用：
```bash
fyne package -os darwin -icon assets/icon.svg -name Kownloader
```

这会创建一个 `Kownloader.app` 文件，双击运行即可，Dock 会显示正确的图标。

### 方法 2: 清除 macOS 图标缓存

如果直接运行二进制文件，可以尝试清除图标缓存：

```bash
# 清除图标缓存
sudo rm -rf /Library/Caches/com.apple.iconservices.store
killall Finder
killall Dock
```

然后重新运行应用。

### 方法 3: 手动创建 .app bundle

1. 创建应用目录结构：
```bash
mkdir -p Kownloader.app/Contents/MacOS
mkdir -p Kownloader.app/Contents/Resources
```

2. 复制二进制文件：
```bash
cp kownloader Kownloader.app/Contents/MacOS/Kownloader
chmod +x Kownloader.app/Contents/MacOS/Kownloader
```

3. 创建 Info.plist：
```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleExecutable</key>
    <string>Kownloader</string>
    <key>CFBundleIdentifier</key>
    <string>com.kownloader.app</string>
    <key>CFBundleName</key>
    <string>Kownloader</string>
    <key>CFBundleIconFile</key>
    <string>icon.icns</string>
</dict>
</plist>
```

4. 将 SVG 图标转换为 .icns 格式（需要安装 iconutil 或使用在线工具）

### 快速测试

如果只是想测试图标是否设置成功，可以：

1. 重新编译应用：
```bash
go build -o kownloader
```

2. 完全退出应用（如果正在运行）

3. 重新启动应用：
```bash
./kownloader -gui
```

4. 检查窗口标题栏是否显示图标（如果显示，说明图标设置成功）

注意：macOS Dock 图标可能需要应用打包成 .app bundle 才能正确显示。

