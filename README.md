# hif2jpg

[English](#english)

## 中文

`hif2jpg` 是一个带图形界面的照片转换工具，可以把目录中的 HEIC / HIF / HEIF 照片转换为 JPG，并将结果保存到该目录下的 `jpg` 子目录。

### 特色

- 纯 Go 实现，无 CGO 依赖，便于交叉编译
- 原生 GUI 对话框：输入 JPG 质量、选择照片目录、查看转换进度
- 支持 Sony、Canon、Fujifilm 等相机生成的 HEIC / HIF 照片
- 自动应用图像旋转信息，并尽可能保留 Exif（Orientation 会重置为 1）
- 使用 [gen2brain/h265](https://github.com/gen2brain/h265) 解码 HEVC，支持 10-bit、4:2:2 和网格分块图像

### 使用

从 [Releases](https://github.com/BennyThink/hif2jpg/releases) 下载适合你系统和 CPU 架构的程序并运行。输入 JPG 质量（1–100，默认 95），然后选择照片目录。转换后的文件位于所选目录的 `jpg` 子目录。

### 构建

需要 Go 1.25 或更新版本。以下命令可在 Linux、macOS 或 Windows 上交叉编译：

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/hif2jpg-windows-amd64.exe .
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/hif2jpg-windows-arm64.exe .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-darwin-amd64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-darwin-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-linux-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-linux-arm64 .
```

Windows 使用 `-H=windowsgui` 隐藏控制台窗口。macOS 程序尚未签名，首次运行时可能需要在“系统设置 → 隐私与安全性”中允许。Linux 图形对话框需要系统提供 `zenity`、`kdialog` 或 `qarma`（通常可通过发行版包管理器安装）。

### 依赖

- [gen2brain/h265](https://github.com/gen2brain/h265)：HEVC / HEIC 解码
- [ncruces/zenity](https://github.com/ncruces/zenity)：跨平台原生对话框

## English

`hif2jpg` is a GUI photo converter. It converts HEIC, HIF, and HEIF images in a selected directory to JPG and saves them in a `jpg` subdirectory.

### Features

- Pure Go with no CGO dependency; easy to cross-compile
- Native GUI dialogs for JPEG quality, folder selection, and conversion progress
- Supports camera images from Sony, Canon, Fujifilm, and other manufacturers
- Applies image rotation and preserves Exif metadata when possible (Orientation is reset to 1)
- HEVC decoding by [gen2brain/h265](https://github.com/gen2brain/h265), including 10-bit, 4:2:2, and tiled images

### Usage

Download the binary for your operating system and CPU architecture from [Releases](https://github.com/BennyThink/hif2jpg/releases), then run it. Enter a JPEG quality from 1 to 100 (default 95) and choose a photo directory. Converted files are written to its `jpg` subdirectory.

### Build

Go 1.25 or newer is required. These commands cross-compile on Linux, macOS, or Windows:

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/hif2jpg-windows-amd64.exe .
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/hif2jpg-windows-arm64.exe .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-darwin-amd64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-darwin-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-linux-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/hif2jpg-linux-arm64 .
```

The Windows build uses `-H=windowsgui` to hide the console window. macOS binaries are unsigned, so the first launch may require approval under **System Settings → Privacy & Security**. Linux GUI dialogs require `zenity`, `kdialog`, or `qarma` to be installed (often available through the distribution's package manager).

### Dependencies

- [gen2brain/h265](https://github.com/gen2brain/h265): HEVC / HEIC decoding
- [ncruces/zenity](https://github.com/ncruces/zenity): native cross-platform dialogs
