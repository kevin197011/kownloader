# Kownloader

一个用 Go 语言实现的自动识别视频平台（抖音、TikTok、YouTube、Bilibili）并下载视频的工具。

## 功能特性

- ✅ 自动识别视频平台（TikTok、抖音、YouTube、Bilibili）
- ✅ TikTok 视频下载（已实现）
- ✅ YouTube 视频下载（已实现）
- ✅ 图形界面（GUI）支持
- ✅ 命令行（CLI）支持
- ⏳ 抖音视频下载（待实现）
- ⏳ Bilibili 视频下载（待实现）

## 安装

### 从源码构建

```bash
# 克隆仓库
git clone <repository-url>
cd kownloader

# 安装依赖
go mod download

# 构建
go build -o kownloader

# 或者直接运行
go run main.go -url <video_url>
```

## 使用方法

### GUI 模式（推荐）

```bash
# 启动图形界面
./kownloader -gui
```

GUI 界面功能：
- 输入视频 URL，自动识别平台
- 选择输出目录
- 实时显示下载进度
- 显示下载状态和结果

### 命令行模式

```bash
# 下载 TikTok 视频
./kownloader -url "https://www.tiktok.com/@username/video/1234567890123456789"

# 下载 YouTube 视频
./kownloader -url "https://www.youtube.com/watch?v=VIDEO_ID"

# 指定输出目录
./kownloader -url "https://www.youtube.com/watch?v=VIDEO_ID" -output ./videos
```

## 支持的平台

### TikTok
- 支持完整 URL：`https://www.tiktok.com/@username/video/1234567890123456789`
- 支持短链接：`https://vm.tiktok.com/xxxxx/`

### YouTube
- 支持完整 URL：`https://www.youtube.com/watch?v=VIDEO_ID`
- 支持短链接：`https://youtu.be/VIDEO_ID`
- 支持嵌入链接：`https://www.youtube.com/embed/VIDEO_ID`
- 支持 YouTube Shorts：`https://www.youtube.com/shorts/VIDEO_ID`
- 自动选择最佳视频质量（优先 MP4 格式）

## 项目结构

```
kownloader/
├── main.go                    # 主程序入口（CLI 模式）
├── gui.go                     # GUI 界面实现
├── go.mod                     # Go 模块定义
├── assets/
│   └── icon.svg              # 应用图标
├── internal/
│   ├── parser/
│   │   └── platform.go       # 平台识别模块
│   └── downloader/
│       ├── downloader.go      # 下载器接口
│       ├── tiktok.go          # TikTok 下载器实现
│       └── youtube.go         # YouTube 下载器实现
└── README.md                  # 项目文档
```

## 开发计划

- [x] TikTok 视频下载
- [x] YouTube 视频下载
- [x] 图形界面（GUI）
- [x] 进度显示
- [ ] 抖音视频下载
- [ ] Bilibili 视频下载
- [ ] 批量下载支持
- [ ] 视频质量选择（YouTube）

## 许可证

MIT License

Copyright (c) 2025 kk

