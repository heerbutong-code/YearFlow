# YearFlow · 流年

English · [简体中文](README.zh-CN.md)

A small always-on-top clock for Windows. Drag it to a quiet corner. Double-click the time to start a Pomodoro.

![YearFlow showing the clock, a focus session in coral, and a break in green](docs/preview.png)

**[Download the Windows installer](https://github.com/heerbutong-code/YearFlow/releases/latest/download/YearFlow-Setup-x64.msi)** · [Portable EXE](https://github.com/heerbutong-code/YearFlow/releases/latest/download/YearFlow.exe) · [Release notes and checksums](https://github.com/heerbutong-code/YearFlow/releases/latest)

## Get started

YearFlow runs on **Windows 10 version 1809 or later and Windows 11, x64**. It uses native Windows APIs and works offline. The menus follow your Windows display language, with Chinese and English available.

- **Installer** — Run `YearFlow-Setup-x64.msi` to install for your Windows account. Open **YearFlow** from Start.
- **Portable** — Save `YearFlow.exe` wherever you like and run it directly. The two builds use the same settings.

**Upgrading from 1.0?** Quit the old clock from its tray menu first. Then run the new MSI or replace your portable EXE. Opening another copy while YearFlow is running brings the existing clock back to the primary display.

## Start with Windows

Right-click the clock or tray icon and select **Start with Windows**. It is off by default. Enabling it creates `YearFlow - AutoStart.lnk` in your Windows Startup folder for the next sign-in. Select the same item again to remove the shortcut. No administrator access is required.

The shortcut points to the copy you opened. If you move the portable EXE, enable the option again from the new location. Turn it off before deleting the portable version. Uninstalling the MSI removes the shared startup shortcut. If startup is blocked, check **Settings → Apps → Startup** in Windows.

## Check the download

Starting with v1.1.0, both downloads carry a **self-signed** Authenticode signature with subject `CN=heerbutong-code`. This does not independently verify the publisher's identity. Windows may still show **Unknown publisher** or report an untrusted root. The installer makes no changes to your trusted certificates.

Open **Properties → Digital Signatures** to view the signer. Run the following commands in PowerShell and compare the file hashes with `SHA256SUMS.txt` on the same release page.

```powershell
Get-FileHash .\YearFlow-Setup-x64.msi -Algorithm SHA256
Get-FileHash .\YearFlow.exe -Algorithm SHA256
```

SHA-256 fingerprint of the v1.1.0 signing certificate (different from a file hash)

```text
3C0B489A484909CFA254500512E43ACDB14FABF6BC25C6BB746AE7BC565C46FA
```

## Controls

| Action | How |
| --- | --- |
| Move the clock | Drag the digits. The position is saved when you release. |
| Start, pause or resume | Double-click the digits, hover and click the right button, or press **Space**. |
| Stop a session or skip a break | Press **Esc** or use the right-click menu. |
| Change appearance | Right-click the clock or tray icon to toggle seconds, choose light or dark, set size or adjust opacity. |
| Click through to the app underneath | Enable **Click through**. Click the YearFlow tray icon once to turn it off. |
| Find a missing window | Open YearFlow again to unlock the clock and move it to the primary display. |
| Exit | Right-click the clock or tray icon and choose **Quit YearFlow**. |

Keyboard shortcuts work while the clock has focus. The clock stays above normal desktop windows. Exclusive full-screen apps, other topmost windows and secure Windows screens can cover it.

## One Pomodoro at a time

The coral ring shows remaining focus time. It turns green when a break starts automatically. Every fourth completed session earns a long break. After the break, the clock returns to local time and waits for you to start again.

Right-click **Pomodoro length** to choose a preset. Changes made during a session apply to the next round.

| Focus | Short break | Long break |
| ---: | ---: | ---: |
| 15 min | 3 min | 10 min |
| **25 min** | **5 min** | **15 min** |
| 45 min | 10 min | 20 min |
| 50 min | 10 min | 30 min |

The default is **25 / 5 / 15**. You can turn off the completion sound. Windows notification preferences may silence alerts. The timer counts time spent asleep and never starts a new focus session unattended.

## Settings and removal

Preferences live in `%LOCALAPPDATA%\YearFlow\settings.json`. Click-through, active timers and the completed-session count reset on exit. YearFlow sends no telemetry.

Quit YearFlow, then remove it from **Settings → Apps** or delete the portable EXE. To reset preferences, delete only `settings.json` while the app is closed.

## Build from source

On Windows x64, install [Go](https://go.dev/dl/) 1.22 or newer. In PowerShell, from the repository root, run

```powershell
.\build.ps1
```

The script runs tests and `go vet`, builds the icon and manifest with [go-winres](https://github.com/tc-hib/go-winres), and writes `build\YearFlow.exe`. The first build needs network access for the resource tool. The application itself uses only the Go standard library and Windows system DLLs.

To also build `build\YearFlow-Setup-x64.msi`, extract [WiX 3.14.1 binaries](https://github.com/wixtoolset/wix3/releases/tag/wix3141rtm) and point the script to the folder containing `candle.exe` and `light.exe`.

```powershell
.\build.ps1 -Wix 'C:\Tools\wix3141'
```

Use `go test ./...` to run the tests separately. Add `-Artwork` to the build script to regenerate the icon files and preview using the window renderer.

Local builds are unsigned by default. For a signed build, add `-SigningThumbprint '<40-hex-digit thumbprint>'` using your own code-signing certificate in `Cert:\CurrentUser\My`. For a self-signed test certificate, also pass `-AllowSelfSigned`. The script signs the EXE before packaging, then signs the MSI.
