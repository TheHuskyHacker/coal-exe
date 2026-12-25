# 🪨 coal.exe

A retro "Naughty/Nice Analyzer" gag for Christmas. Send it to someone who deserves coal this year.

![verdict](https://img.shields.io/badge/verdict-NAUGHTY-red?style=flat-square) ![license](https://img.shields.io/badge/license-MIT-green?style=flat-square) ![santa](https://img.shields.io/badge/santa%20approved-no-critical?style=flat-square)

## What It Does

**coal.exe** is a Windows terminal program that runs a dramatic fake analysis:

1. **System Init** — Fake loading bars connect to "North Pole servers," load coal reserves, and calibrate the Naughty-O-Meter™
2. **Behavioral Scan** — Roasts the user with findings like "342 pizza orders this year," "you did NOT call grandma," and "avg bedtime: 2:47 AM" while a naughty meter climbs to MAX
3. **The Verdict** — ASCII art coal drops with a dramatic **VERDICT: NAUGHTY** and a notice about "premium artisanal coal (sustainably sourced)"
4. **File Appeal** — `ERROR 0xC0A1: Appeal rejected — "Lol no. You know what you did."`
5. **The Reveal** — A sweet message from Santa saying it was all a joke. Merry Christmas!

There's also a **web version** (`index.html`) styled like a Windows 95 program with falling snow, scanlines, and a working taskbar.

## Download

Grab `coal.exe` from the [Releases](https://github.com/TheHuskyHacker/coal-exe/releases) page, or build it yourself.

## Usage

### Windows .exe
Just double-click `coal.exe` or run it in a terminal. No dependencies — it's a standalone binary.

```
.\coal.exe
```

### Web Version
Open `index.html` in any browser. No dependencies, no build step.

## Build from Source

Requires [Go](https://go.dev/dl/).

```bash
# Native (whatever OS you're on)
go build -o coal.exe main.go

# Cross-compile for Windows from Linux/Mac
GOOS=windows GOARCH=amd64 go build -o coal.exe main.go
```

## GitHub Pages (Web Version)

1. Go to repo **Settings** → **Pages**
2. Set source to **Deploy from a branch**
3. Select **main** / **root**
4. Live at `https://thehuskyhacker.github.io/coal-exe/`

## License

MIT — do whatever you want with it. Merry Christmas. 🎄
