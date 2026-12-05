package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
)

// ------------------------------------------------------------------ renkler

var useColor = isTTY()

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func cyan(s string) string   { return paint("36", s) }
func yellow(s string) string { return paint("33", s) }
func red(s string) string    { return paint("91", s) }
func bold(s string) string   { return paint("1", s) }
func dim(s string) string    { return paint("2", s) }

// Paket numaraları: siyah arka planda da görünen, çok açık olmayan yeşil.
func numColor(s string) string { return paint("38;5;34", s) }

func showBanner() {
	fmt.Println(cyan(strings.TrimRight(logo, "\n")))
	fmt.Println(dim("  " + tagline + "\n"))
}

// ------------------------------------------------------------------ ekran

func termSize() (int, int) {
	rows, cols := 24, 80
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return rows, cols
	}
	f := strings.Fields(string(out))
	if len(f) == 2 {
		if r, err := strconv.Atoi(f[0]); err == nil && r > 0 {
			rows = r
		}
		if c, err := strconv.Atoi(f[1]); err == nil && c > 0 {
			cols = c
		}
	}
	return rows, cols
}

func clearScreen() { fmt.Print("\033[2J\033[H") }
func hideCursor()  { fmt.Print("\033[?25l") }
func showCursor()  { fmt.Print("\033[?25h") }

// center metni, görünür genişliği width olacak şekilde ortalar.
func center(text string, width, cols int) string {
	pad := (cols - width) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + text
}

// -------------------------------------------------------------- paket adları

var acronyms = map[string]bool{
	"obs": true, "vlc": true, "kde": true, "gtk": true, "cli": true, "gui": true,
	"usb": true, "vpn": true, "gpu": true, "cpu": true, "pdf": true, "sdk": true,
	"api": true, "ssh": true, "dns": true, "iso": true,
}

// displayName "obs-studio" -> "OBS Studio", "obsidian" -> "Obsidian"
func displayName(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range parts {
		if acronyms[strings.ToLower(w)] {
			parts[i] = strings.ToUpper(w)
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		parts[i] = string(r)
	}
	return strings.Join(parts, " ")
}

// Masaüstü ortamı olan paketler. Tek başına "kde" gibi adlar bilerek yok.
var deNames = map[string]bool{
	"plasma-meta": true, "plasma-desktop": true, "plasma": true, "kde-plasma": true,
	"gnome": true, "xfce4": true, "cinnamon": true, "mate": true, "lxqt": true,
	"lxde": true, "budgie": true, "budgie-desktop": true, "cosmic": true,
	"cosmic-session": true, "deepin": true, "enlightenment": true,
}

func isDE(name string) bool { return deNames[strings.ToLower(name)] }

// styleCode listedeki paket adının rengini ANSI kodu olarak döndürür:
// 1 yıldır güncellenmeyen kırmızı, kurulu olan açık yeşil, CachyOS deposu mavi.
// Hiçbiri değilse boş döner (renksiz).
func styleCode(p Package) string {
	switch {
	case p.stale():
		return "91"
	case p.Installed:
		return "38;5;120"
	case strings.HasPrefix(p.Repo, "cachyos"):
		return "38;5;32"
	}
	return ""
}

func nameStyle(p Package) string {
	code := styleCode(p)
	if code == "" {
		return p.Name
	}
	return paint(code, p.Name)
}

// ------------------------------------------------------------------ girdi

var stdin = bufio.NewReader(os.Stdin)

func readLine(prompt string) (string, bool) {
	fmt.Print(prompt)
	s, err := stdin.ReadString('\n')
	if err != nil && s == "" {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(s)), true
}

// askYesNo evet/hayır sorusu. def sadece Enter'a basılırsa geçerli olan cevaptır.
func askYesNo(q string, def bool) bool {
	ans, ok := readLine(q + " " + ynHint(def) + " ")
	if !ok {
		return false
	}
	switch ans {
	case "":
		return def
	case "e", "evet", "y", "yes":
		return true
	}
	return false
}
