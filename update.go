package main

import (
	"fmt"
	"strings"
	"time"
)

// updateFrame sistem güncellemesi için "N Paket / %xx / çubuk" çerçevesini basar.
func updateFrame(total, pct int, failed bool, prevLines *int) {
	_, cols := termSize()
	var lines []string

	label := fmt.Sprintf("%d %s", total, T("packs"))
	if total == 0 {
		switch {
		case failed:
			label = T("update_failed")
		case pct >= 100:
			label = T("up_to_date")
		default:
			label = T("update_wait")
		}
	}
	lines = append(lines, center(label, utf8Len(label), cols))
	lines = append(lines, "")

	pctStr := fmt.Sprintf("%%%d", pct)
	lines = append(lines, center(pctStr, len(pctStr), cols))

	filled := pct * barWidth / 100
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}
	barColor := "38;5;250"
	if failed {
		barColor = "31"
	}
	bar := "[" + paint(barColor, strings.Repeat("#", filled)) + strings.Repeat(" ", barWidth-filled) + "]"
	lines = append(lines, center(bar, barWidth+2, cols))

	if *prevLines > 0 {
		fmt.Printf("\033[%dA", *prevLines)
	}
	for _, l := range lines {
		fmt.Print(l, "\033[K\n")
	}
	*prevLines = len(lines)
}

// runUpdate: `apm` (argümansız) -> resmi depoları ve varsa AUR'u günceller.
// Pacman'in kendi "(i/N)" sayacı toplam paket sayısını (N Packs) verir.
func runUpdate(helper string) {
	clearScreen()
	showBanner()
	hideCursor()
	defer showCursor()

	snapPath, redundant := takeSnapshot("update")

	var prevLines int
	var out strings.Builder
	total := 0
	updateFrame(total, 0, false, &prevLines)

	onUpdate := func(_ string, _ int, n int, filePct int) {
		if n > 0 {
			total = n
		}
		updateFrame(total, filePct, false, &prevLines)
	}

	err := runPhase("sudo", []string{"pacman", "-Syu", "--noconfirm"}, onUpdate, &out)
	if err == nil && helper != "" {
		total = 0
		err = runPhase(helper, []string{"-Sua", "--noconfirm"}, onUpdate, &out)
	}

	if err != nil {
		updateFrame(total, 100, true, &prevLines)
	} else {
		updateFrame(total, 100, false, &prevLines)
		if snapPath != "" && redundant {
			for pct := 101; pct <= 110; pct += 3 {
				updateFrame(total, pct, false, &prevLines)
				time.Sleep(40 * time.Millisecond)
			}
			deleteSnapshot(snapPath)
			updateFrame(total, 100, false, &prevLines)
		}
	}

	fmt.Println()
	readLine(T("press_enter") + " ")
	logAction("update", fullLog(out.String(), err))
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// fullLog, apm log'da gösterilecek metni hazırlar: pacman/yay çıktısı, hata varsa sonuna eklenir.
func fullLog(output string, err error) string {
	if err == nil {
		return output
	}
	if output == "" {
		return err.Error()
	}
	return output + "\n" + err.Error()
}
