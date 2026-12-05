// APM - Atomic Package Manager (Go sürümü)
// Arch Linux için pacman + AUR sarmalayıcısı.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if os.Geteuid() == 0 {
		showBanner()
		fmt.Println(T("root"))
		os.Exit(1)
	}

	helper := findHelper()
	args := os.Args[1:]
	// Boş/yalnızca boşluk içeren girdiler paket araması başlatmasın.
	filtered := args[:0]
	for _, arg := range args {
		if strings.TrimSpace(arg) != "" {
			filtered = append(filtered, arg)
		}
	}
	args = filtered

	switch {
	case len(args) >= 1 && args[0] == "log":
		showLogs(strings.Join(args[1:], " "))
	case len(args) == 0:
		runUpdate(helper)
	default:
		runInstallFlow(args, helper)
	}
}

// querySlot: komut satırındaki tek bir arama teriminin o anki durumu.
// pkgs bir kez getirilip kalıcı olarak saklanır; panelden Delete ile geri
// dönüldüğünde arama tekrarlanmaz, sadece karar (done/skip/pkg) sıfırlanır.
type querySlot struct {
	query       string
	pkgs        []Package
	done        bool
	skip        bool
	skipDisplay string
	removal     bool // true ise pkg kurulu+güncel, silinecek
	pkg         Package
}

// runInstallFlow: komut satırındaki her kelime ayrı bir arama olarak işlenir.
// Tek terimde seçili paketin açıklama kutusu, birden fazla terimde ise
// o ana kadar seçilenlerin paneli gösterilir (bkz. selector.go/runSelector).
// Son terim işlenince (ya da hepsi atlanınca) kurulum/güncelleme tek seferde başlar.
func runInstallFlow(queries []string, helper string) {
	multi := len(queries) > 1
	slots := make([]querySlot, len(queries))
	for i, q := range queries {
		slots[i].query = q
	}

	qi := 0
	for qi < len(queries) {
		s := &slots[qi]

		if s.pkgs == nil && !s.skip {
			clearScreen()
			showBanner()
			if helper == "" {
				fmt.Println(dim(T("nohelper")))
			}
			pop := fetchPopularity(s.query)
			pkgs := rank(search(s.query, helper), s.query, pop)
			if len(pkgs) == 0 {
				fmt.Println(red(sprintf(T("noresults"), s.query)))
				s.skip, s.skipDisplay, s.done = true, displayName(s.query), true
				qi++
				continue
			}
			enrich(pkgs)
			s.pkgs = pkgs
		}

		var panel []selPanelItem
		if multi {
			for i := 0; i < qi; i++ {
				ps := slots[i]
				if ps.done && !ps.skip {
					plain, colored := panelLabel(ps.pkg)
					panel = append(panel, selPanelItem{plain: plain, colored: colored, slot: i})
				}
			}
		}

		res := runSelector(s.pkgs, panel, multi)
		switch res.action {
		case selAbort:
			return // Ctrl+C/Ctrl+D: tamamen vazgeç
		case selSkip:
			s.skip, s.skipDisplay, s.done = true, displayName(s.query), true
			qi++
		case selPanelDelete:
			idx := res.panelSlot
			slots[idx].done, slots[idx].skip, slots[idx].removal = false, false, false
			slots[idx].pkg = Package{}
			qi = idx // o query'e geri dön, araması zaten önbellekte
		case selPick:
			p := s.pkgs[res.pkgIndex]
			cur := installedVersion(p.Name)
			if cur != "" && !isOutdated(cur, p.Version) {
				// Kurulu ve güncel bir paket tekrar seçildi: sadece onay alınır,
				// gerçek silme en sonda, diğer bütün seçimler bitince tek seferde yapılır.
				if confirmRemoval(p) {
					s.done, s.removal, s.pkg = true, true, p
				} else {
					s.skip, s.skipDisplay, s.done = true, displayName(p.Name), true
				}
			} else {
				s.done, s.pkg = true, p
			}
			qi++
		}
	}

	var entries []queueEntry
	var chosen []Package
	var toRemove []Package
	for _, s := range slots {
		if s.skip {
			entries = append(entries, queueEntry{Display: s.skipDisplay, Skipped: true})
			continue
		}
		entries = append(entries, queueEntry{Display: displayName(s.pkg.Name)})
		if s.removal {
			toRemove = append(toRemove, s.pkg)
		} else {
			chosen = append(chosen, s.pkg)
		}
	}

	if len(chosen) == 0 && len(toRemove) == 0 {
		return
	}

	if len(chosen) > 0 {
		var official, aur []string
		for _, p := range chosen {
			if p.Repo == "aur" {
				aur = append(aur, p.Name)
			} else {
				official = append(official, p.Name)
			}
		}
		installEntries := entriesFor(entries, chosen)
		clearScreen()
		err, out := installQueue(installEntries, official, aur, helper)
		logAction(namesOf(chosen), fullLog(out, err))
	}

	if len(toRemove) > 0 {
		var names []string
		for _, p := range toRemove {
			names = append(names, p.Name)
		}
		removeEntries := entriesFor(entries, toRemove)
		clearScreen()
		err, out := removeQueue(removeEntries, names)
		logAction(namesOf(toRemove)+" (-)", fullLog(out, err))
	}
}

// entriesFor: sadece verilen paket kümesine ait isim satırlarını (sırayı koruyarak) döndürür.
func entriesFor(all []queueEntry, pkgs []Package) []queueEntry {
	want := map[string]bool{}
	for _, p := range pkgs {
		want[displayName(p.Name)] = true
	}
	var out []queueEntry
	for _, e := range all {
		if !e.Skipped && want[e.Display] {
			out = append(out, e)
		}
	}
	return out
}

func namesOf(pkgs []Package) string {
	var names []string
	for _, p := range pkgs {
		names = append(names, displayName(p.Name))
	}
	return strings.Join(names, " ")
}

func sprintf(format, a string) string {
	return strings.Replace(format, "%s", a, 1)
}
