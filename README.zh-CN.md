# 流年 · YearFlow

[English](README.md) · 简体中文

一款用 Go 编写的 Windows 置顶时钟。把时间拖到屏幕一角，双击数字就能开始一轮番茄钟。

![流年的三种状态，从左至右为时钟、珊瑚色专注倒计时和绿色休息倒计时](docs/preview.png)

**[下载安装包](https://github.com/heerbutong-code/YearFlow/releases/latest/download/YearFlow-Setup-x64.msi)** · [下载免安装版](https://github.com/heerbutong-code/YearFlow/releases/latest/download/YearFlow.exe) · [版本说明与文件校验值](https://github.com/heerbutong-code/YearFlow/releases/latest)

## 安装

支持 **Windows 10 1809 及以上版本、Windows 11 的 x64 系统**。程序调用 Windows 原生接口，可离线运行。菜单随 Windows 显示语言切换，提供中文和英文。

- **安装版**　运行 `YearFlow-Setup-x64.msi`，仅为当前用户安装。完成后在开始菜单搜索 **YearFlow**。
- **免安装版**　把 `YearFlow.exe` 放到喜欢的目录，双击即可运行。两个版本共用同一份设置。

安装包和程序尚未签名，Windows 可能提示发布者未知。可在下载目录打开 PowerShell，运行 `Get-FileHash .\YearFlow-Setup-x64.msi -Algorithm SHA256`，将结果与发布页的 `SHA256SUMS.txt` 对照。

## 使用

| 想做什么 | 操作 |
| --- | --- |
| 移动时钟 | 按住数字拖动，松开后自动记住位置。 |
| 开始、暂停或继续 | 双击数字，或将鼠标移入后点击右侧按钮。也可以按**空格键**。 |
| 结束专注或跳过休息 | 按 **Esc**，或在右键菜单中选择对应操作。 |
| 调整外观 | 右键点击时钟或托盘图标，可显示秒数、切换深浅色、调整大小和不透明度。 |
| 点击时钟下方的内容 | 打开**鼠标穿透**。单击系统托盘中的流年图标即可关闭。 |
| 找回时钟 | 再次打开程序，会关闭鼠标穿透并把时钟移回主屏右上角。 |
| 退出 | 右键点击时钟或托盘图标，选择**退出流年**。 |

快捷键只在时钟窗口获得焦点时生效。流年可以浮在普通桌面窗口上方。独占全屏应用、其他置顶窗口、锁屏或系统安全提示可能遮住时钟。

## 番茄钟

珊瑚色进度环表示剩余专注时间。专注结束后，进度环变绿，自动进入休息。每完成 4 轮专注，安排一次长休。休息结束后显示本地时间，等你手动开始下一轮。

右键选择**番茄钟时长**即可更换预设。计时期间更改的时长从下一轮开始生效。

| 专注 | 短休 | 长休 |
| ---: | ---: | ---: |
| 15 分钟 | 3 分钟 | 10 分钟 |
| **25 分钟** | **5 分钟** | **15 分钟** |
| 45 分钟 | 10 分钟 | 20 分钟 |
| 50 分钟 | 10 分钟 | 30 分钟 |

默认使用 **25 / 5 / 15**。可在菜单里关闭提示音，通知显示受 Windows 通知设置影响。电脑休眠期间经过的时间会计入倒计时，唤醒后不会自动开始新一轮专注。

## 设置与卸载

偏好设置保存在 `%LOCALAPPDATA%\YearFlow\settings.json`。退出后会重置鼠标穿透、当前倒计时和已完成轮数。流年不收集使用数据。

先退出流年。安装版可在 Windows **设置 → 应用** 中卸载，免安装版直接删除 EXE 即可。如需重置偏好，请在退出后单独删除 `settings.json`。

## 从源码构建

在 Windows x64 上安装 [Go](https://go.dev/dl/) 1.22 或更新版本，在仓库根目录打开 PowerShell 运行

```powershell
.\build.ps1
```

脚本会运行测试和 `go vet`，通过 [go-winres](https://github.com/tc-hib/go-winres) 嵌入图标和应用清单，生成 `build\YearFlow.exe`。首次构建需要联网取得资源打包工具。程序运行时仅依赖 Go 标准库和 Windows 系统组件。

如需同时构建 `build\YearFlow-Setup-x64.msi`，请解压 [WiX 3.14.1 二进制包](https://github.com/wixtoolset/wix3/releases/tag/wix3141rtm)，将包含 `candle.exe` 和 `light.exe` 的目录传给脚本。

```powershell
.\build.ps1 -Wix 'C:\Tools\wix3141'
```

可单独运行 `go test ./...` 验证测试。给构建脚本添加 `-Artwork` 参数可用窗口绘制代码重新生成图标和预览图。
