<div align="center">

<img src="src/res/icon.png" width="112" alt="xKi4o Cleaner logo">

# xKi4o Cleaner

**The all-in-one Windows 10 / 11 cleaner, optimizer and tweaker — one portable exe, no telemetry, in English and Bulgarian.**

Clean junk safely, apply 100 reversible tweaks, check that nothing broke, boost games, update Windows and drivers, check your disks, GPU and network — and undo anything in one click.

[![Release](https://img.shields.io/github/v/release/Ki4o112/xKi4o-Cleaner?label=version&color=2a9dff)](../../releases/latest)
[![Downloads](https://img.shields.io/github/downloads/Ki4o112/xKi4o-Cleaner/total?color=3ee8b0)](../../releases)
![Windows 10 / 11](https://img.shields.io/badge/Windows-10%20%7C%2011-b47cff)
[![License: MIT](https://img.shields.io/badge/license-MIT-8c97b2)](LICENSE)

### [⬇ Download xKi4oCleaner.exe](../../releases/latest/download/xKi4oCleaner.exe)

<img src="docs/screenshots/home.png" width="880" alt="xKi4o Cleaner — PC health">

</div>

## Quick start

1. Download **xKi4oCleaner.exe** from the [latest release](../../releases/latest) — no installer.
2. Run it and allow the administrator prompt.
3. If Windows SmartScreen says *"Windows protected your PC"* (the exe is not code-signed), click **More info → Run anyway**.

At every start the app asks what you will use it for — **All**, **Cleanup**, **Tweaks & speed**, **PC health**, **Gaming** or **Easy** (the six main sections with big buttons) — and the menu, the start page and the quick actions follow. The **Focus** button at the top left of the menu changes it any time, and Settings can stop the question (the app then starts with the last choice). **F1** shows the keys.

Needs Windows 10 or 11 (64-bit) and the WebView2 Runtime, which Windows 11 already has. New versions are offered by the app itself.

## Features

| | |
| --- | --- |
| **PC health** | A live dashboard — processor, graphics card (temperature and video memory on NVIDIA), memory, system drive and network — with one score, what lowers it, and one button for what is recommended |
| **Cleanup** | Caches and temporary files of Windows, browsers, games and apps — the size of each before you clean |
| **Programs** | Uninstall with a scan for leftovers (like Revo), remove Store apps, update programs with winget, and install the programs you pick in one go (like Ninite) |
| **Debloat** | Everything [Win11Debloat](https://github.com/Raphire/Win11Debloat) by Raphire does, built in: 97 changes plus 12 of the app's own (telemetry, ads, Bing and Copilot, Recall, widgets, the taskbar, Start, File Explorer, Windows Update…) and 162 Store and maker apps to remove, with its recommended choice, presets and taking back |
| **Check** | Are the tweaks and Debloat working? What Windows changed back, the services Windows needs, crashes, freezes and blue screens that began after the changes (with the likely change and Undo), protection, updates, the internet — checked by itself once a day |
| **Modes** | Balanced, Games or Saver in one click on PC health — the power plan, Windows' background work and game mode together |
| **Tweaker** | Over 100 Windows tweaks and one-click presets (Essential, Gaming, Privacy, Ultimate); switching one off brings back exactly what you had |
| **Memory and game mode** | Free RAM; close the programs you choose while you play and start them again after — by hand or by itself when any game starts, with memory freed as the game starts and after it closes; a frame counter (FPS, 1% low, frame time) with a small box above the game, through Intel's [PresentMon](https://github.com/GameTechDev/PresentMon) — downloaded on request, nothing is injected into the game |
| **Disks** | Disk Analyzer (with "What can I delete?"), disk health (S.M.A.R.T., what the errors mean and what helps), TRIM and defragmentation, duplicates, empty folders, broken shortcuts |
| **Graphics card** | Live sensors (temperature, power, fans, clocks on NVIDIA), checks (refresh rate, PCIe lanes, Resizable BAR, HAGS), go back to an older driver or download one from NVIDIA, and remove the driver like DDU — with a copy to put it back |
| **OLED** | Tests the panel with 11 full-screen patterns (dead and stuck pixels, burn-in, tint, banding, motion): you mark what is wrong, the app says what it is and what is new since last time. Then the best refresh rate, HDR, brightness and Windows settings for games, films, streams, work or panel care — all with one button or only the ones you choose, and back again |
| **Updates** | Search for Windows and driver updates and install the ones you tick, with a restore point and a log — through Windows Update itself |
| **System info** | Processor, graphics card, memory sticks, motherboard, drives, monitors, security and battery — with tips (XMP, old drivers) and a report to copy |
| **Network** | Switch DNS (Cloudflare recommended, Google, AdGuard…) after a speed test that shows the fastest for you; a connection check (ping, jitter, lost packets); ping to Counter-Strike 2, Fortnite and League of Legends servers by region; flush the DNS cache |
| **Merge connections** | Use several internet connections at once (Wi-Fi + Ethernet + phone) for more speed, through [net-merge](https://github.com/rohit267/net-merge) — downloaded and controlled from here, with live per-adapter speeds, each adapter's share of connections and an "Evenly" sharing choice (net-merge stays a separate program; nothing is bundled) |
| **Benchmark** | Processor (one core and all cores), memory, a drive and the graphics card in points, with an analysis, recommendations and a bottleneck check at 1080p/1440p/4K based on [Tom's Hardware's GPU](https://www.tomshardware.com/reviews/gpu-hierarchy,4388.html) and [CPU](https://www.tomshardware.com/reviews/cpu-hierarchy,4312.html) benchmark hierarchies — the drive test uses one temporary file that is deleted at the end |
| **Passwords** | Check whether a password has leaked ([Have I Been Pwned](https://haveibeenpwned.com/Passwords) — only the first 5 characters of its SHA-1 hash leave the PC) and see the passwords of saved Wi-Fi networks |
| **Blue screens** | The last crashes and sudden power-offs, explained in plain words with what helps and a button to the right place (driver updates, the graphics driver, Windows' memory test, drive health, Windows repair) |
| **Recover files** | Find deleted photos, documents and videos with Microsoft's [Windows File Recovery](https://support.microsoft.com/en-us/windows/windows-file-recovery-61f5b28a-f5b8-3cc2-0f8e-a63cb4e1d4c4), installed and driven from the app; what is found is saved to another drive |
| **Viruses** | A quick, full or folder scan with Windows Defender's own engine; what is still active can be removed with one button |
| **Browser extensions** | Every extension in Chrome, Edge, Brave, Vivaldi, Opera and Firefox, with what it may do and the risky ones marked — read only |
| **PC report** | One HTML page on the Desktop with the system, security, drive health, free space, network, startup programs, extensions and the last benchmark — read only |
| **Internet speed test** | Download, upload, ping and jitter against Cloudflare's speed test server |
| **Processes** | What runs and what it uses, a priority (now or remembered for the program), Efficiency mode and pause — games are never touched, so no anti-cheat flags the app |
| **Startup** | What starts with Windows, how long the start takes and what slows it, and programs that start a minute or two later so the desktop is ready sooner |
| **System** | Startup apps, Windows repair (DISM, SFC, disk check) and quick fixes (Explorer, icons, Store, Winsock, the shader cache for games that stutter) |
| **Automatic cleaning** | Daily, weekly or monthly, with no window; open apps and sensitive categories are left out |
| **Restore Center** | Puts back what the app changed; every operation has a step-by-step log |
| **History of changes** | Everything the app changed, by day — undo the last tweak or a startup change right there, search it, save it as a file |
| **Focus and the look** | Asked at every start: All, Cleanup, Tweaks & speed, PC health, Gaming or Easy — the menu follows. Dark, light or as Windows; favourite sections, an icons-only menu, a compact density; Ctrl+K searches everything, F1 shows the keys |

<p align="center">
<img src="docs/screenshots/cleanup.png" width="430" alt="Cleanup">
<img src="docs/screenshots/programs.png" width="430" alt="Programs">
<img src="docs/screenshots/debloat.png" width="430" alt="Debloat">
<img src="docs/screenshots/tweaker.png" width="430" alt="Tweaker">
<img src="docs/screenshots/check.png" width="430" alt="Check the changes">
<img src="docs/screenshots/disk.png" width="430" alt="Disk Analyzer">
<img src="docs/screenshots/sysinfo.png" width="430" alt="System info">
<img src="docs/screenshots/gpu.png" width="430" alt="Graphics card">
<img src="docs/screenshots/oled.png" width="430" alt="OLED">
<img src="docs/screenshots/updates.png" width="430" alt="Updates">
<img src="docs/screenshots/network.png" width="430" alt="Network and DNS">
<img src="docs/screenshots/merge.png" width="430" alt="Merge connections">
<img src="docs/screenshots/game.png" width="430" alt="Game mode">
<img src="docs/screenshots/viruses.png" width="430" alt="Virus scanner">
<img src="docs/screenshots/passwords.png" width="430" alt="Passwords">
<img src="docs/screenshots/processes.png" width="430" alt="Processes">
<img src="docs/screenshots/startup.png" width="430" alt="Startup">
<img src="docs/screenshots/memory.png" width="430" alt="Memory">
</p>

## Is it safe?

- It deletes only caches and temporary data that Windows and the apps rebuild. Documents, downloads, browser history, passwords, game saves and app settings are never touched.
- Files you pick yourself (Disk Analyzer, duplicates) go to the Recycle Bin and can be restored.
- Windows Update is never turned off; updates install only when you pick them. Defender, hibernation, power plans and startup apps change only when you switch them yourself.
- A restore point is made before system changes, and every tweak can be undone. DNS changes go back with one click too.
- No telemetry. The app itself only asks GitHub whether there is a new version (this can be turned off); programs are installed and updated through winget. Only when you press the button: the password check asks Have I Been Pwned (with 5 characters of the hash, never the password), and the frame counter downloads PresentMon from GitHub.

## FAQ

**Why does it need administrator rights?** Most caches, the tweaks and the uninstaller need them. Programs the app starts again (after game mode or an update) run without them.

**Can I keep it running in the background?** Yes — the button next to minimize sends it to the tray, next to the clock. Click the icon to open it again. When a long job ends there, Windows shows a notification.

**Does automatic cleaning need the app open?** No. Windows' Task Scheduler starts it at the chosen time. Turn it off in Settings before you delete the app.

**Can I have the old blue look back?** Yes — Settings → Theme → Ocean. The accent colour is chosen right below it.

**Windows Defender says "Trojan:Win32/Bearfoos" — is it a virus?** No — it is a false positive. The `!ml` at the end means Defender's machine-learning guess, not a known virus: an unsigned exe that cleans files, reads processes and changes settings looks suspicious to it. What you can do:
1. Check that your file is the real one: its SHA-256 must match the one under the [release](../../releases/latest) (PowerShell: `Get-FileHash .\xKi4oCleaner.exe`). Download it only from this page.
2. Report the false positive to Microsoft — [submit the file here](https://www.microsoft.com/en-us/wdsi/filesubmission) ("Software developer" or "Home customer", "Incorrectly detected"). Once Microsoft clears it, the warning goes away for everyone.
3. If you trust the file, you can restore it yourself in Windows Security → Protection history. The app never turns Defender off and never adds exceptions by itself.

**How do I undo something?** Switch the tweak off, or open the Restore Center: tweaks, startup changes, deleted files and registry backups are all there.

## Build from source

You need [Go 1.24 or newer](https://go.dev/dl/).

```sh
git clone https://github.com/Ki4o112/xKi4o-Cleaner.git
cd xKi4o-Cleaner
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o xKi4oCleaner.exe ./src
```

<details>
<summary>Tests, the interface, releases</summary>

- `go test ./...` runs everywhere; the Windows tests run on Windows or under Wine (`GOOS=windows go test -c -o wtests.exe ./src`). On a real PC they only read the system.
- The app is in `src/`. The interface is `src/ui/app.html`; after changing it run `python src/ui/build_ui.py`. `src/tests/ui_flows.py` checks it in Chromium with its demo backend.
- The icon and version info are in `src/res/` (`windres -i app.rc -O coff -o ../rsrc_windows_amd64.syso`).
- A release: set the version in `src/version.go` and `src/res/app.rc`, add it to `CHANGELOG.md` (English and Bulgarian), push, then run **Actions → Build and release**.

</details>

## Credits

Made by **xKi4o**. Built with [go-webview2](https://github.com/jchv/go-webview2), [Go](https://go.dev) and the [Inter](https://github.com/rsms/inter) font. The frame counter uses Intel's [PresentMon](https://github.com/GameTechDev/PresentMon) (MIT, downloaded on request), the password check [Have I Been Pwned](https://haveibeenpwned.com/Passwords), and recovering files Microsoft's Windows File Recovery. The cleaning rules were checked against [BleachBit](https://www.bleachbit.org) and [Winapp2](https://github.com/MoscaDotTo/Winapp2), RAM cleaning follows [Mem Reduct](https://github.com/henrypp/memreduct), and the Tweaker follows the lists of [Sparkle](https://github.com/Parcoil/Sparkle), [WinUtil](https://github.com/ChrisTitusTech/winutil) and the [ReviOS playbook](https://github.com/meetrevision/playbook) — everything was written anew. Licenses of the components are in `src/third_party/` and on the app's Credits page.

## License

[MIT](LICENSE) © 2026 xKi4o. Provided as is, without warranty.

---

<details>
<summary><b>На български</b></summary>

**xKi4o Cleaner** е внимателен почистващ инструмент за Windows — един файл, без инсталация, на български и английски.

**Как се пуска:** свали **xKi4oCleaner.exe** от [последната версия](../../releases/latest), пусни го и разреши администраторските права. Ако SmartScreen каже *„Windows защити компютъра ви“*, натисни **Още информация → Изпълни въпреки това**.

**Какво може:** здраве на компютъра с една оценка, почистване на кеш и временни файлове (и автоматично по график), деинсталиране с остатъци, обновяване на програми, инсталиране на много програми наведнъж (като Ninite), проверка дали парола е изтичала и запазените Wi-Fi пароли, обяснение на сините екрани, възстановяване на изтрити файлове, брояч на кадри в игрите, около 80 туийка с връщане назад и пресети (Игри, Поверителност…), освобождаване на RAM, режим „Игри“, анализ и здраве на дисковете, дубликати, празни папки, информация за системата, смяна на DNS с тест на скоростта, контекстното меню, процеси, стартиращи програми, поправка на Windows и център за възстановяване.

**Безопасно ли е:** трие само кеш и временни данни. Лични файлове, история, пароли и запазени игри не се пипат. Избраните от теб файлове отиват в кошчето. Windows Update, Defender, хибернацията, плановете за захранване и стартиращите програми се променят само ако ти ги превключиш.

**Windows Defender казва „Trojan:Win32/Bearfoos“:** това е фалшива тревога. `!ml` значи предположение на машинното обучение на Defender, не познат вирус — неподписан exe, който трие файлове и сменя настройки, му изглежда подозрителен. Провери, че SHA-256 на файла съвпада с този под [версията](../../releases/latest), и докладвай грешката на Microsoft [тук](https://www.microsoft.com/en-us/wdsi/filesubmission). Ако вярваш на файла, можеш сам да го върнеш от Windows Security → История на защитата. Програмата никога не изключва Defender и не добавя изключения сама.

**Във фона:** бутонът до „минимизирай“ скрива програмата в трея, до часовника — тя продължава да работи.

</details>
