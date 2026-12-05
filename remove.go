package main

import (
	"fmt"
	"strings"
	"time"
)

// confirmRemoval: kullanıcı kurulu+güncel bir paketi tekrar seçtiğinde çağrılır.
// Adını, varsa ona bağımlı paketleri gösterir ve evet/hayır sorar.
// Burada paket SİLİNMEZ, sadece onay alınır; gerçek silme işlemi tüm seçimler
// bitince removeQueue ile tek seferde, tek sudo isteğiyle yapılır.
func confirmRemoval(p Package) bool {
	clearScreen()
	showBanner()

	_, cols := termSize()
	name := displayName(p.Name)
	fmt.Println(center(bold(name), utf8Len(name), cols))
	fmt.Println()

	deps := requiredBy(p.Name)
	if len(deps) > 0 {
		fmt.Println(dim(T("blocked")))
		fmt.Println("  " + strings.Join(deps, ", "))
		fmt.Println()
	}

	if askYesNo(T("remove_q"), false) {
		return true
	}
	eraseEffect()
	return false
}

// eraseEffect: "Hayır" denildiğinde ekrandaki yazının silinme hissi verir.
func eraseEffect() {
	time.Sleep(250 * time.Millisecond)
	clearScreen()
}

// removeQueue: onaylanmış bütün paketleri TEK pacman -R çağrısıyla, tek sudo
// isteğiyle siler. İsim yığını + genel yüzde + çubuk aynı install ekranı gibidir.
func removeQueue(entries []queueEntry, names []string) (error, string) {
	if len(names) == 0 {
		return nil, ""
	}

	snapPath, redundant := takeSnapshot("remove")

	hideCursor()
	defer showCursor()
	var prevLines int
	var out strings.Builder
	progressFrame(entries, -1, 0, false, &prevLines)

	err := runPhase("sudo", append([]string{"pacman", "-R", "--noconfirm"}, names...),
		func(name string, _, _, filePct int) {
			progressFrame(entries, currentIndexFallback(entries, name), filePct, false, &prevLines)
		}, &out)

	if err != nil {
		progressFrame(entries, -1, 100, true, &prevLines)
	} else {
		progressFrame(entries, -1, 100, false, &prevLines)
		if snapPath != "" && redundant {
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
	return err, out.String()
}
