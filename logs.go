package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type logEntry struct {
	Time     time.Time `json:"time"`
	Packages string    `json:"packages"`
	Output   string    `json:"output,omitempty"`
}

func logPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	dir := filepath.Join(home, ".local", "share", "apm")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "history.log")
}

// logAction tek satırlık bir JSON kaydı dosyanın sonuna ekler.
func logAction(packages, output string) {
	f, err := os.OpenFile(logPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	e := logEntry{Time: time.Now(), Packages: packages, Output: output}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	fmt.Fprintln(f, string(b))
}

func readLogs() []logEntry {
	f, err := os.Open(logPath())
	if err != nil {
		return nil
	}
	defer f.Close()
	var all []logEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e logEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			all = append(all, e)
		}
	}
	return all
}

// showLogs son 5 kaydı gösterir: 5 en üstte (en eski), 1 en altta (en yeni).
// filter boş değilse, sadece paket adında bu kelime geçen kayıtlar arasından son 5'i gösterir
// (örn. "apm log vlc" -> vlc'nin kurulduğu/silindiği son işlemler).
// Numara seçilirse o kaydın tam çıktısı (pacman/yay logu) yazdırılır.
func showLogs(filter string) {
	all := readLogs()
	if filter != "" {
		var matched []logEntry
		f := strings.ToLower(filter)
		for _, e := range all {
			if strings.Contains(strings.ToLower(e.Packages), f) {
				matched = append(matched, e)
			}
		}
		all = matched
	}
	if len(all) == 0 {
		fmt.Println(dim(T("log_empty")))
		return
	}

	recent := all
	if len(recent) > 5 {
		recent = recent[len(recent)-5:]
	}

	// recent[0] en eski, recent[last] en yeni. 1 numara en yeniye (en alta) ait olmalı.
	n := len(recent)
	for i := n - 1; i >= 0; i-- {
		e := recent[i]
		num := n - i
		fmt.Printf("%s %s; %s\n", numColor(fmt.Sprintf("%d:", num)), timeAgo(e.Time), e.Packages)
	}

	ans, ok := readLine("; ")
	if !ok || ans == "" {
		return
	}
	var idx int
	if _, err := fmt.Sscanf(ans, "%d", &idx); err != nil || idx < 1 || idx > n {
		fmt.Println(red(T("invalid")))
		return
	}
	e := recent[n-idx]
	fmt.Println()
	if strings.TrimSpace(e.Output) == "" {
		fmt.Println(dim(e.Packages))
		return
	}
	fmt.Println(e.Output)
}
