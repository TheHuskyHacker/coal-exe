package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
	cyan   = "\033[36m"
	white  = "\033[37m"
	dim    = "\033[2m"
	brightRed    = "\033[91m"
	brightGreen  = "\033[92m"
	brightYellow = "\033[93m"
	brightCyan   = "\033[96m"
	brightWhite  = "\033[97m"
)

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func sleep(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

func progressBar(label string, width int, delayMs int) {
	for i := 0; i <= width; i++ {
		pct := (i * 100) / width
		filled := strings.Repeat("█", i)
		empty := strings.Repeat("░", width-i)
		fmt.Printf("\r  %s[%s%s] %3d%%", label, green+filled+reset, dim+empty+reset, pct)
		jitter := delayMs + rand.Intn(delayMs/2)
		sleep(jitter)
	}
	fmt.Println()
}

func typeText(text string, delayMs int) {
	for _, ch := range text {
		fmt.Print(string(ch))
		if ch == '.' || ch == '!' || ch == '?' {
			sleep(delayMs * 4)
		} else if ch == ',' {
			sleep(delayMs * 2)
		} else {
			sleep(delayMs)
		}
	}
	fmt.Println()
}

func printBanner() {
	banner := `
   ██████╗ ██████╗  █████╗ ██╗          ███████╗██╗  ██╗███████╗
  ██╔════╝██╔═══██╗██╔══██╗██║          ██╔════╝╚██╗██╔╝██╔════╝
  ██║     ██║   ██║███████║██║          █████╗   ╚███╔╝ █████╗
  ██║     ██║   ██║██╔══██║██║          ██╔══╝   ██╔██╗ ██╔══╝
  ╚██████╗╚██████╔╝██║  ██║███████╗ ██╗ ███████╗██╔╝ ██╗███████╗
   ╚═════╝ ╚═════╝ ╚═╝  ╚═╝╚══════╝ ╚═╝ ╚══════╝╚═╝  ╚═╝╚══════╝`

	fmt.Println(brightWhite + bold + banner + reset)
	fmt.Println()
	fmt.Println(dim + "  Santa's Naughty/Nice Analyzer v3.12" + reset)
	fmt.Println(dim + "  Licensed to: North Pole Enterprises © 2026" + reset)
	fmt.Println(dim + "  ─────────────────────────────────────────────────────" + reset)
	fmt.Println()
}

func printCoal() {
	coal := `
                        ██████
                    ████░░░░░░████
                  ██░░░░░░░░░░░░░░██
                ██░░░░██░░░░░░░░░░░░██
              ██░░░░██████░░░░░░░░░░░░██
            ██░░░░░░██████░░░░░░░░░░░░░░██
            ██░░░░░░░░██░░░░░░██░░░░░░░░██
          ██░░░░░░░░░░░░░░░░██████░░░░░░░░██
          ██░░░░██░░░░░░░░░░██████░░░░░░░░██
          ██░░██████░░░░░░░░░░██░░░░░░░░░░██
          ██░░██████░░░░░░░░░░░░░░░░██░░░░██
          ██░░░░██░░░░░░░░░░░░░░░░████░░░░██
            ██░░░░░░░░██░░░░░░░░░░████░░██
            ██░░░░░░████░░░░░░░░░░░░░░░░██
              ██░░░░████░░░░░░░░░░░░░░██
                ██░░░░░░░░░░░░░░░░░░██
                  ██░░░░░░░░░░░░░░██
                    ████░░░░░░████
                        ██████                        `

	fmt.Println(white + coal + reset)
}

func main() {
	clearScreen()
	printBanner()
	sleep(1000)

	// Phase 1: Loading
	fmt.Println(cyan + "  [*] Initializing systems..." + reset)
	fmt.Println()

	loadingSteps := []struct {
		label  string
		status string
	}{
		{"Connecting to North Pole    ", yellow + "  ✓ Connection established (ping: 1225ms)" + reset},
		{"Loading naughty_list.db     ", yellow + "  ✓ Database loaded (7.8 billion entries)" + reset},
		{"Loading coal_reserves.dat   ", yellow + "  ✓ Reserves: 2,847,291 lumps available" + reset},
		{"Downloading elf_spyware.dll ", brightRed + "  ⚠ Module loaded (666 KB)" + reset},
		{"Syncing surveillance data   ", brightRed + "  ⚠ 14 elves reported suspicious activity" + reset},
		{"Calibrating Naughty-O-Meter ", yellow + "  ✓ Sensitivity: MAXIMUM" + reset},
	}

	for _, step := range loadingSteps {
		progressBar(step.label, 30, 30)
		fmt.Println(step.status)
		fmt.Println()
	}

	sleep(500)
	fmt.Println(green + bold + "  [✓] Systems initialized. Beginning behavioral analysis..." + reset)
	sleep(1500)

	// Phase 2: Scan
	clearScreen()
	fmt.Println()
	fmt.Println(brightWhite + bold + "  ╔══════════════════════════════════════════════════╗" + reset)
	fmt.Println(brightWhite + bold + "  ║      🔍 BEHAVIORAL ANALYSIS IN PROGRESS 🔍       ║" + reset)
	fmt.Println(brightWhite + bold + "  ╚══════════════════════════════════════════════════╝" + reset)
	fmt.Println()

	scanSteps := []struct {
		label   string
		finding string
	}{
		{"Scanning browser history...        ", brightRed + "  ⚠ 47 suspicious searches found" + reset},
		{"Analyzing screen time...           ", brightRed + "  ⚠ Avg 11.3 hrs/day... yikes" + reset},
		{"Reviewing text messages...         ", yellow + "  ⚠ 3 unread messages from Mom" + reset},
		{"Checking if you called grandma...  ", brightRed + "  ✗ You did NOT call grandma" + reset},
		{"Evaluating diet choices...         ", brightRed + "  ⚠ 342 pizza orders this year" + reset},
		{"Auditing 'Reply All' incidents...  ", brightRed + "  ✗ 7 catastrophic Reply-Alls detected" + reset},
		{"Reviewing sleep schedule...        ", yellow + "  ⚠ Avg bedtime: 2:47 AM" + reset},
		{"Scanning for good deeds...         ", brightYellow + "  🔍 Searching... still searching..." + reset},
		{"Cross-referencing excuses.db...    ", brightRed + "  ⚠ 94% match with known excuses" + reset},
		{"Computing final verdict...         ", brightRed + "  🎅 Santa is shaking his head..." + reset},
	}

	for _, step := range scanSteps {
		progressBar(step.label, 25, 40)
		fmt.Println(step.finding)
		fmt.Println()
		sleep(300)
	}

	// Naughty meter
	fmt.Println(dim + "  ┌─────────────────────────────────────────────────┐" + reset)
	fmt.Print(dim + "  │ NAUGHTY-O-METER™: " + reset)

	meterWidth := 30
	for i := 0; i <= meterWidth; i++ {
		var color string
		pct := float64(i) / float64(meterWidth)
		if pct < 0.3 {
			color = green
		} else if pct < 0.6 {
			color = yellow
		} else if pct < 0.8 {
			color = brightRed
		} else {
			color = red + bold
		}
		fmt.Printf("\r" + dim + "  │ NAUGHTY-O-METER™: " + reset + "[%s%s%s%s] ", color, strings.Repeat("█", i), reset, dim+strings.Repeat("░", meterWidth-i)+reset)
		sleep(60)
	}
	fmt.Println(red + bold + "MAX!" + reset)
	fmt.Println(dim + "  │  Nice ◄────────────────────────────────► Naughty │" + reset)
	fmt.Println(dim + "  └─────────────────────────────────────────────────┘" + reset)

	sleep(2000)

	// Phase 3: Verdict
	clearScreen()
	fmt.Println()
	fmt.Println()

	printCoal()

	fmt.Println()
	fmt.Println(red + bold + "  ╔══════════════════════════════════════════════════╗" + reset)
	fmt.Println(red + bold + "  ║              VERDICT: N A U G H T Y              ║" + reset)
	fmt.Println(red + bold + "  ╚══════════════════════════════════════════════════╝" + reset)
	fmt.Println()

	sleep(500)
	typeText("  After thorough analysis of 847,293 behavioral data points,", 20)
	typeText("  Santa's algorithm has determined that you have been", 20)
	fmt.Println(brightRed + bold + "  IRREDEEMABLY NAUGHTY" + reset + " this year.")
	fmt.Println()
	sleep(300)
	typeText("  Your stocking has been filled with premium artisanal coal.", 20)
	fmt.Println(dim + "  (Sustainably sourced from the North Pole Coal Mines)" + reset)
	fmt.Println()

	fmt.Println(dim + "  ─────────────────────────────────────────────────────" + reset)
	fmt.Println()

	// Prompt
	fmt.Print(brightWhite + "  [A]ppeal  [O]K, I accept my coal    > " + reset)

	var input string
	fmt.Scanln(&input)

	input = strings.ToLower(strings.TrimSpace(input))

	if input == "a" || input == "appeal" {
		fmt.Println()
		fmt.Println(brightRed + bold + "  ╔══════════════════════════════════════════╗" + reset)
		fmt.Println(brightRed + bold + "  ║  ⛔ ERROR 0xC0A1: APPEAL REJECTED        ║" + reset)
		fmt.Println(brightRed + bold + "  ╚══════════════════════════════════════════╝" + reset)
		fmt.Println()
		typeText("  Santa has reviewed your case and says:", 25)
		fmt.Println()
		fmt.Println(yellow + bold + `  "Lol no. You know what you did."` + reset)
		fmt.Println()
		sleep(1000)
	}

	// Merry Christmas reveal
	fmt.Println()
	sleep(500)
	fmt.Println(dim + "  ..." + reset)
	sleep(1500)
	fmt.Println()

	fmt.Println(green + bold + "  ╔══════════════════════════════════════════════════╗" + reset)
	fmt.Println(green + bold + "  ║            🎅 MESSAGE FROM SANTA 🎅               ║" + reset)
	fmt.Println(green + bold + "  ╚══════════════════════════════════════════════════╝" + reset)
	fmt.Println()
	typeText("  Just kidding! Santa knows you've been doing your best", 20)
	typeText("  this year. Nobody's perfect, and that's okay.", 20)
	fmt.Println()
	fmt.Println(brightGreen + bold + "  🎄 MERRY CHRISTMAS! 🎄" + reset)
	fmt.Println()
	fmt.Println(brightCyan + "  🎁 ⛄ 🦌 🔔 ❄️  🎅 ❄️  🔔 🦌 ⛄ 🎁" + reset)
	fmt.Println()
	fmt.Println(dim + "  coal.exe will now self-destruct..." + reset)
	sleep(1000)
	fmt.Println(dim + "  ...just kidding about that too." + reset)
	fmt.Println()
	fmt.Println(dim + "  Press Enter to exit." + reset)
	fmt.Scanln(&input)
	os.Exit(0)
}
