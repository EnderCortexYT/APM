package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// ============================================================ tuş okuma

type key int

const (
	keyNone key = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyCtrlUp
	keyCtrlDown
	keyCtrlLeft
	keyCtrlRight
	keyEnter
	keyDelete
	keyEscape
	keyQ
	keyAbort
)

// sttyRaw stty'ye doğru terminale (os.Stdin) karşı komut verir.
func sttyRaw(args ...string) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	_ = cmd.Run()
}

func enableRawMode()   { sttyRaw("-echo", "cbreak") }
func restoreTermMode() { sttyRaw("echo", "-cbreak") }

// readKey stdin'den tek bir tuş olayı okur. Escape sequence'lerin devamını
// kısa bir read-deadline ile bekler: devam gelmezse tek başına basılmış
// Escape olarak kabul eder.
func readKey() key {
	var b [1]byte
	n, err := os.Stdin.Read(b[:])
	if err != nil || n == 0 {
		return keyAbort
	}
	switch b[0] {
	case 3, 4: // Ctrl+C, Ctrl+D
		return keyAbort
	case '\r', '\n':
		return keyEnter
	case 'q', 'Q':
		return keyQ
	case 0x1b:
		return readEscapeSeq()
	}
	return keyNone
}

func readEscapeSeq() key {
	_ = os.Stdin.SetReadDeadline(time.Now().Add(15 * time.Millisecond))
	defer os.Stdin.SetReadDeadline(time.Time{})

	var buf [8]byte
	n, err := os.Stdin.Read(buf[:])
	if err != nil || n == 0 {
		return keyEscape // devamı gelmedi: tek başına ESC
	}
	switch string(buf[:n]) {
	case "[A":
		return keyUp
	case "[B":
		return keyDown
	case "[C":
		return keyRight
	case "[D":
		return keyLeft
	case "[1;5A":
		return keyCtrlUp
	case "[1;5B":
		return keyCtrlDown
	case "[1;5C":
		return keyCtrlRight
	case "[1;5D":
		return keyCtrlLeft
	case "[3~":
		return keyDelete
	}
	return keyNone
}

// ============================================================ sonuç tipi

type selAction int

const (
	selPick selAction = iota
	selSkip
	selAbort
	selPanelDelete
)

type selResult struct {
	action    selAction
	pkgIndex  int // selPick: pkgs içindeki indeks
	panelSlot int // selPanelDelete: silinecek querySlot indeksi
}

// selPanelItem "Seçilenler" panelinde gösterilen tek satır.
type selPanelItem struct {
	plain   string
	colored string
	slot    int // slots dizisindeki orijinal indeks (Delete için)
}

type selMode int

const (
	modeGrid selMode = iota
	modePanel
)

// ============================================================ grid hücreleri

type cellInfo struct {
	plain   string
	colored string
	width   int
}

func buildCells(pkgs []Package) []cellInfo {
	cells := make([]cellInfo, len(pkgs))
	for i, p := range pkgs {
		num := fmt.Sprintf("%d)", i+1)
		plain := num + " " + p.Name
		text := numColor(num) + " "
		if p.Repo == "aur" {
			plain = num + " aur/" + p.Name
			text += dim("aur/")
		}
		text += nameStyle(p)
		if isDE(p.Name) {
			plain += " DE"
			text += " " + dim("DE")
		}
		cells[i] = cellInfo{plain: plain, colored: text, width: utf8.RuneCountInString(plain)}
	}
	return cells
}

// buildRows hücreleri satırlara böler. rows[0] en alt satırdır (1, 2, 3 ...);
// son eleman (en yüksek indeks) üst satırdır ve eksik kalabilir.
func buildRows(cells []cellInfo, cols int) (rows [][]int, perRow int) {
	maxW := 0
	for _, c := range cells {
		if c.width > maxW {
			maxW = c.width
		}
	}
	cellW := maxW + 4
	perRow = (cols - 2) / cellW
	if perRow < 1 {
		perRow = 1
	}
	for start := 0; start < len(cells); start += perRow {
		end := start + perRow
		if end > len(cells) {
			end = len(cells)
		}
		row := make([]int, 0, end-start)
		for i := start; i < end; i++ {
			row = append(row, i)
		}
		rows = append(rows, row)
	}
	return rows, perRow
}

// ============================================================ küçük yardımcılar

func reverseVideo(s string) string { return "\033[7m" + s + "\033[0m" }

func colorWrap(s, code string) string {
	if code == "" {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

// panelLabel bir paketi panel satırı için (düz, renkli) adıyla döndürür.
func panelLabel(p Package) (plain, colored string) {
	name := displayName(p.Name)
	return name, colorWrap(name, styleCode(p))
}

func borderColor(p Package) string {
	if c := styleCode(p); c != "" {
		return c
	}
	if p.Repo == "aur" {
		return "2" // dim beyaz
	}
	return ""
}

// padRight s'yi width genişliğine kadar boşlukla tamamlar (rune bazlı).
func padRight(s string, width int) string {
	w := utf8.RuneCountInString(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

// padBetween left'i sola, right'ı sağa yaslar; sığmazsa left kısaltılır.
func padBetween(left, right string, width int) string {
	lw, rw := utf8.RuneCountInString(left), utf8.RuneCountInString(right)
	if lw+rw+1 > width {
		left = truncate(left, width-rw-1)
		lw = utf8.RuneCountInString(left)
	}
	gap := width - lw - rw
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

// truncate s'yi width'e kısaltır, sığmazsa sonuna "…" ekler.
func truncate(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width <= 1 {
		return "…"
	}
	return string(r[:width-1]) + "…"
}

// ============================================================ çizim

func boxWidth(cols int) int {
	w := cols - 4
	if w < 20 {
		w = 20
	}
	return w
}

func drawBox(code string, lines []string, cols int) {
	w := boxWidth(cols)
	top := "/" + strings.Repeat("-", w-2) + "\\"
	bot := "\\" + strings.Repeat("-", w-2) + "/"
	fmt.Println("  " + colorWrap(top, code))
	for _, l := range lines {
		fmt.Println("  " + colorWrap("|  "+padRight(l, w-4)+"  |", code))
	}
	fmt.Println("  " + colorWrap(bot, code))
}

func descBoxLines(p Package, cols int) (string, []string) {
	w := boxWidth(cols)
	inner := w - 4
	meta := p.Version
	if !p.Updated.IsZero() {
		meta = timeAgo(p.Updated) + " · " + p.Version
	}
	line1 := padBetween(displayName(p.Name), meta, inner)
	line2 := truncate(p.Desc, inner)
	return borderColor(p), []string{line1, line2}
}

func panelBoxLines(panel []selPanelItem, mode selMode, panelCur int, cols int) []string {
	w := boxWidth(cols)
	inner := w - 4
	lines := make([]string, 0, len(panel)+1)
	lines = append(lines, padRight(T("selected_label"), inner))
	for i, it := range panel {
		line := "· " + it.plain
		if mode == modePanel && i == panelCur {
			lines = append(lines, reverseVideo(padRight(truncate(line, inner), inner)))
		} else {
			colored := "· " + it.colored
			pad := inner - utf8.RuneCountInString(line)
			if pad < 0 {
				pad = 0
			}
			lines = append(lines, colored+strings.Repeat(" ", pad))
		}
	}
	return lines
}

func renderSelector(pkgs []Package, cells []cellInfo, rows [][]int, cur int, mode selMode,
	multi bool, panel []selPanelItem, panelCur int) {

	clearScreen()
	showBanner()
	fmt.Println()

	cellW := 0
	for _, c := range cells {
		if c.width+4 > cellW {
			cellW = c.width + 4
		}
	}
	for r := len(rows) - 1; r >= 0; r-- {
		var sb strings.Builder
		sb.WriteString("  ")
		for _, idx := range rows[r] {
			text := cells[idx].colored
			if idx == cur && mode == modeGrid {
				text = reverseVideo(cells[idx].plain)
			}
			sb.WriteString(text)
			sb.WriteString(strings.Repeat(" ", cellW-cells[idx].width))
		}
		fmt.Println(strings.TrimRight(sb.String(), " "))
	}
	fmt.Println()

	_, cols := termSize()
	if multi {
		drawBox("", panelBoxLines(panel, mode, panelCur, cols), cols)
	} else {
		code, lines := descBoxLines(pkgs[cur], cols)
		drawBox(code, lines, cols)
	}
	fmt.Println()

	fmt.Print("  ; " + nameStyle(pkgs[cur]) + "\r\n")
}

// ============================================================ ana döngü

// runSelector tek bir query'nin grid+desc/panel ekranını yönetir.
// multi true ise ve panel doluysa Ctrl+ok ile panele geçilebilir.
func runSelector(pkgs []Package, panel []selPanelItem, multi bool) selResult {
	enableRawMode()
	hideCursor()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-sigCh:
			restoreTermMode()
			showCursor()
			os.Exit(1)
		case <-done:
		}
	}()
	defer func() {
		close(done)
		signal.Stop(sigCh)
		showCursor()
		restoreTermMode()
	}()

	cells := buildCells(pkgs)
	cur := 0
	mode := modeGrid
	panelCur := 0

	for {
		_, cols := termSize()
		rows, perRow := buildRows(cells, cols)
		renderSelector(pkgs, cells, rows, cur, mode, multi, panel, panelCur)

		k := readKey()

		if mode == modePanel {
			switch k {
			case keyUp, keyLeft, keyCtrlUp, keyCtrlLeft:
				if panelCur > 0 {
					panelCur--
				}
			case keyDown, keyRight, keyCtrlDown, keyCtrlRight:
				if panelCur < len(panel)-1 {
					panelCur++
				}
			case keyDelete:
				return selResult{action: selPanelDelete, panelSlot: panel[panelCur].slot}
			case keyEscape:
				mode = modeGrid
			case keyAbort:
				return selResult{action: selAbort}
			}
			continue
		}

		r, c := cur/perRow, cur%perRow
		switch k {
		case keyLeft:
			if c > 0 {
				cur--
			}
		case keyRight:
			if c < len(rows[r])-1 {
				cur++
			}
		case keyUp:
			if r+1 < len(rows) {
				nr := r + 1
				nc := c
				if nc > len(rows[nr])-1 {
					nc = len(rows[nr]) - 1
				}
				cur = nr*perRow + nc
			}
		case keyDown:
			if r > 0 {
				cur = (r-1)*perRow + c
			}
		case keyEnter:
			return selResult{action: selPick, pkgIndex: cur}
		case keyEscape, keyQ:
			return selResult{action: selSkip}
		case keyCtrlUp, keyCtrlDown, keyCtrlLeft, keyCtrlRight:
			if multi && len(panel) > 0 {
				mode = modePanel
				if panelCur >= len(panel) {
					panelCur = len(panel) - 1
				}
			}
		case keyAbort:
			return selResult{action: selAbort}
		}
	}
}
