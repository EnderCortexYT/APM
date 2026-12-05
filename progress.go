package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const barWidth = 60

// queueEntry tek bir satırda gösterilen paket: seçilmişse adı, atlanmışsa "Skipped".
type queueEntry struct {
	Display string
	Skipped bool
	Done    bool
}

// progressFrame ekranın ortasına paket adlarını, yüzdeyi ve çubuğu basar.
// prevLines, bir önceki çizimde kaç satır basıldığını tutar ki yerinde güncellensin.
func progressFrame(entries []queueEntry, current int, pct int, failed bool, prevLines *int) {
	_, cols := termSize()

	var lines []string
	for i, e := range entries {
		text := e.Display
		switch {
		case e.Skipped:
			text = dim(T("skipped"))
		case e.Done:
			text = dim(e.Display)
		case i == current:
			text = bold(e.Display)
		}
		lines = append(lines, center(text, utf8Len(entries[i].displayPlain()), cols))
	}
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
	barColor := "38;5;250" // açık gri, çok karanlık değil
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

func (e queueEntry) displayPlain() string {
	if e.Skipped {
		return T("skipped")
	}
	return e.Display
}

func utf8Len(s string) int { return len([]rune(s)) }

var (
	stepRe = regexp.MustCompile(`^\((\d+)/(\d+)\)\s+\S+\s+([\w.+-]+)`)
	pctRe  = regexp.MustCompile(`(\d{1,3})%`)
)

// phaseUpdate: name = işlenen paket, index/total = pacman'in kendi "(i/N)" sayacı
// (henüz görülmediyse 0), filePct = o anki dosyanın indirme/kurulum yüzdesi.
type phaseUpdate func(name string, index, total, filePct int)

// runPhase pacman/yay'i sessizce çalıştırır, çıktısını kimseye göstermeden okur,
// (i/N) ve yüzde bilgisini çıkarıp onUpdate ile bildirir. Hiçbir ham log ekrana basılmaz.
// log nil değilse, pacman/yay'in ürettiği her satır (apm log'da sonra görülebilsin diye) oraya yazılır.
func runPhase(name string, args []string, onUpdate phaseUpdate, log *strings.Builder) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	// sudo/makepkg bazen stdin ister; apm zaten --noconfirm kullanıyor ama
	// olası bir soruda askıda kalmamak için stdin'i kapalı bırakıyoruz.
	if err := cmd.Start(); err != nil {
		return err
	}

	var lastName string
	var lastIndex, lastTotal int64
	r := bufio.NewReader(out)
	var buf strings.Builder
	for {
		b, err := r.ReadByte()
		if err != nil {
			break
		}
		if b == '\n' || b == '\r' {
			line := strings.TrimSpace(stripAnsi(buf.String()))
			buf.Reset()
			if line == "" {
				continue
			}
			if log != nil {
				log.WriteString(line)
				log.WriteString("\n")
			}
			if m := stepRe.FindStringSubmatch(line); m != nil {
				lastName = m[3]
				atomic.StoreInt64(&lastIndex, int64(atoiSafe(m[1])))
				atomic.StoreInt64(&lastTotal, int64(atoiSafe(m[2])))
				onUpdate(lastName, int(lastIndex), int(lastTotal), 0)
			}
			if m := pctRe.FindStringSubmatch(line); m != nil {
				if n, e := strconv.Atoi(m[1]); e == nil {
					onUpdate(lastName, int(atomic.LoadInt64(&lastIndex)), int(atomic.LoadInt64(&lastTotal)), n)
				}
			}
			continue
		}
		buf.WriteByte(b)
	}
	return cmd.Wait()
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripAnsi(s string) string { return ansiRe.ReplaceAllString(s, "") }

// installQueue seçilen paketleri (resmi + AUR) tek seferde kurar/günceller,
// ekranda sadece isim yığını + genel yüzde + çubuğu gösterir.
func installQueue(entries []queueEntry, official, aur []string, helper string) (error, string) {
	total := len(official) + len(aur)
	if total == 0 {
		return nil, ""
	}
	var out strings.Builder

	snapPath, redundant := takeSnapshot("install")

	hideCursor()
	defer showCursor()
	var prevLines int
	progressFrame(entries, -1, 0, false, &prevLines)

	done := 0
	update := func(curName string, _ int, _ int, filePct int) {
		overallPct := ((done*100 + filePct) * 100) / (total * 100)
		progressFrame(entries, currentIndexFallback(entries, curName), overallPct, false, &prevLines)
	}

	var failed error

	if len(official) > 0 {
		args := append([]string{"pacman", "-S", "--noconfirm"}, official...)
		err := runPhase("sudo", args, update, &out)
		done += len(official)
		if err != nil {
			failed = err
		}
	}

	if failed == nil && len(aur) > 0 {
		if helper == "" {
			failed = fmt.Errorf(T("aur_nohelper"))
		} else {
			err := runPhase(helper, append([]string{"-S", "--noconfirm"}, aur...), update, &out)
			done += len(aur)
			if err != nil {
				failed = err
			}
		}
	}

	if failed != nil {
		progressFrame(entries, -1, 100, true, &prevLines)
	} else {
		progressFrame(entries, -1, 100, false, &prevLines)
		if snapPath != "" && redundant {
			// Zaten otomatik anlık görüntü alan bir sistemdeyiz; apm'in kendi
			// anlık görüntüsü gereksiz, temizlik adımını görünür kılmak için
			// çubuk kısa süreliğine %110'a kadar çıkar.
			for pct := 101; pct <= 110; pct += 3 {
				progressFrame(entries, -1, pct, false, &prevLines)
				time.Sleep(40 * time.Millisecond)
			}
			deleteSnapshot(snapPath)
			progressFrame(entries, -1, 100, false, &prevLines)
		}
	}

	fmt.Println()
	readLine(T("press_enter") + " ")
	return failed, out.String()
}

func currentIndexFallback(entries []queueEntry, name string) int {
	for i, e := range entries {
		if !e.Skipped && strings.EqualFold(stripVersionSuffix(e.Display), name) {
			return i
		}
	}
	return -1
}

func stripVersionSuffix(s string) string { return s }
