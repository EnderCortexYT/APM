package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Package struct {
	Repo, Name, Version, Desc string
	Votes                     int       // sadece AUR paketlerinde dolu
	Updated                   time.Time // son güncelleme tarihi (bilinmiyorsa sıfır)
	Installed                 bool
}

// stale: paket bir yıldan uzun süredir güncelleme almıyor mu?
func (p Package) stale() bool {
	return !p.Updated.IsZero() && time.Since(p.Updated) > 365*24*time.Hour
}

func findHelper() string {
	for _, name := range []string{"yay", "paru"} {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	return ""
}

var (
	headerRe = regexp.MustCompile(`^([\w.+-]+)/(\S+)\s+(\S+)`)
	votesRe  = regexp.MustCompile(`\(\+(\d+)\s+[\d.]+\)`)
)

// search pacman/yay çıktısını okuyup paket listesi döndürür.
// Hangi depo olursa olsun (extra, core, cachyos, cachyos-extra, aur...) olduğu gibi okunur;
// CachyOS gibi sonradan eklenen bir depo pacman.conf'ta tanımlıysa burada otomatik çıkar.
func search(query, helper string) []Package {
	bin := "pacman"
	if helper != "" {
		bin = helper
	}
	cmd := exec.Command(bin, "-Ss", "--color", "never", query)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
			return nil
		}
	}

	var pkgs []Package
	lines := strings.Split(string(out), "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" || strings.HasPrefix(line, " ") {
			continue
		}
		m := headerRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		p := Package{Repo: m[1], Name: m[2], Version: m[3]}
		if vm := votesRe.FindStringSubmatch(line); vm != nil {
			p.Votes, _ = strconv.Atoi(vm[1])
		}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], " ") {
			p.Desc = strings.TrimSpace(lines[i+1])
			i++
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// isVariant paketin -git, -bin gibi bir türev olup olmadığını söyler.
func isVariant(name string) bool {
	for _, suf := range []string{"-git", "-bin", "-nightly", "-beta", "-svn", "-hg", "-dev", "-appimage", "-debug", "-docs"} {
		if strings.HasSuffix(name, suf) {
			return true
		}
	}
	return false
}

// tier: 0 = adı birebir aynı, 1 = kelime sınırında başlıyor (obs -> obs-studio),
// 2 = adın ortasında geçiyor (obs -> obsidian), 3 = sadece açıklamada geçiyor
func tier(p Package, q string) int {
	n := strings.ToLower(p.Name)
	switch {
	case n == q:
		return 0
	case strings.HasPrefix(n, q+"-"), strings.HasPrefix(n, q+"_"):
		return 1
	case strings.HasPrefix(n, q), strings.Contains(n, q):
		return 2
	case strings.Contains(strings.ToLower(p.Desc), q):
		return 3
	}
	return 4
}

// rank: önce arama eşleşmesi (tier), sonra aynı tier içinde popülerliğe göre sıralar.
func rank(pkgs []Package, query string, pop map[string]float64) []Package {
	q := strings.ToLower(query)
	sort.SliceStable(pkgs, func(i, j int) bool {
		a, b := pkgs[i], pkgs[j]
		ta, tb := tier(a, q), tier(b, q)
		if ta != tb {
			return ta < tb
		}
		pa, okA := pop[strings.ToLower(a.Name)]
		pb, okB := pop[strings.ToLower(b.Name)]
		if okA != okB {
			return okA
		}
		if okA && pa != pb {
			return pa > pb
		}
		aAur, bAur := a.Repo == "aur", b.Repo == "aur"
		if aAur != bAur {
			return !aAur
		}
		if a.Votes != b.Votes {
			return a.Votes > b.Votes
		}
		aVar, bVar := isVariant(a.Name), isVariant(b.Name)
		if aVar != bVar {
			return !aVar
		}
		return len(a.Name) < len(b.Name)
	})

	seen := map[string]bool{}
	var uniq []Package
	for _, p := range pkgs {
		if !seen[p.Name] {
			seen[p.Name] = true
			uniq = append(uniq, p)
		}
	}
	return uniq
}

type pkgstatsResp struct {
	PackagePopularities []struct {
		Name       string  `json:"name"`
		Popularity float64 `json:"popularity"`
	} `json:"packagePopularities"`
}

// fetchPopularity pkgstats.archlinux.de'den paket popülerliğini çeker (kurulum oranı).
// İnternet yoksa ya da API cevap vermezse nil döner; sıralama yine çalışır.
func fetchPopularity(query string) map[string]float64 {
	words := strings.Fields(query)
	if len(words) == 0 {
		return nil
	}
	u := "https://pkgstats.archlinux.de/api/packages?limit=1000&query=" + url.QueryEscape(strings.Join(words, "-"))
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var r pkgstatsResp
	if json.NewDecoder(resp.Body).Decode(&r) != nil {
		return nil
	}
	m := make(map[string]float64, len(r.PackagePopularities))
	for _, p := range r.PackagePopularities {
		m[strings.ToLower(p.Name)] = p.Popularity
	}
	return m
}

// installedSet sistemde kurulu bütün paketlerin adlarını döndürür.
func installedSet() map[string]bool {
	m := map[string]bool{}
	out, err := exec.Command("pacman", "-Qq").Output()
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m[l] = true
		}
	}
	return m
}

const monthNames = "Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec"

var (
	yearRe     = regexp.MustCompile(`\b((?:19|20)\d{2})\b`)
	dayMonthRe = regexp.MustCompile(`\b(\d{1,2})\s+(` + monthNames + `)\b`)
	monthDayRe = regexp.MustCompile(`\b(` + monthNames + `)\s+(\d{1,2})\b`)
)

// parseBuildDate pacman -Si çıktısındaki "Build Date" satırını (LC_ALL=C) okur.
func parseBuildDate(v string) time.Time {
	y := yearRe.FindStringSubmatch(v)
	if y == nil {
		return time.Time{}
	}
	mon, day := "", 15
	if m := dayMonthRe.FindStringSubmatch(v); m != nil {
		mon, day = m[2], atoiSafe(m[1])
	} else if m := monthDayRe.FindStringSubmatch(v); m != nil {
		mon, day = m[1], atoiSafe(m[2])
	}
	if mon == "" {
		return time.Time{}
	}
	t, err := time.Parse("2006 Jan 2", fmt.Sprintf("%s %s %d", y[1], mon, day))
	if err != nil {
		return time.Time{}
	}
	return t
}

func atoiSafe(s string) int { n, _ := strconv.Atoi(s); return n }

// fetchOfficialDates resmi/CachyOS gibi depo paketlerinin yapım tarihini pacman -Si ile okur.
func fetchOfficialDates(specs []string) map[string]time.Time {
	m := map[string]time.Time{}
	for start := 0; start < len(specs); start += 100 {
		end := start + 100
		if end > len(specs) {
			end = len(specs)
		}
		args := append([]string{"-Si", "--color", "never"}, specs[start:end]...)
		cmd := exec.Command("pacman", args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		out, _ := cmd.Output()
		name := ""
		for _, line := range strings.Split(string(out), "\n") {
			key, val, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			switch strings.TrimSpace(key) {
			case "Name":
				name = strings.TrimSpace(val)
			case "Build Date":
				if t := parseBuildDate(val); !t.IsZero() && name != "" {
					m[name] = t
				}
			}
		}
	}
	return m
}

// fetchAURDates AUR paketlerinin son değişiklik tarihini AUR RPC'den alır.
func fetchAURDates(names []string) map[string]time.Time {
	m := map[string]time.Time{}
	client := &http.Client{Timeout: 4 * time.Second}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for start := 0; start < len(names); start += 60 {
		end := start + 60
		if end > len(names) {
			end = len(names)
		}
		chunk := names[start:end]
		wg.Add(1)
		go func() {
			defer wg.Done()
			var sb strings.Builder
			sb.WriteString("https://aur.archlinux.org/rpc/?v=5&type=info")
			for _, n := range chunk {
				sb.WriteString("&arg[]=" + url.QueryEscape(n))
			}
			resp, err := client.Get(sb.String())
			if err != nil {
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return
			}
			var r struct {
				Results []struct {
					Name         string
					LastModified int64
				} `json:"results"`
			}
			if json.NewDecoder(resp.Body).Decode(&r) != nil {
				return
			}
			mu.Lock()
			for _, p := range r.Results {
				if p.LastModified > 0 {
					m[p.Name] = time.Unix(p.LastModified, 0)
				}
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	return m
}

// enrich listedeki paketlere "kurulu mu" ve "son güncelleme" bilgisini ekler.
func enrich(pkgs []Package) {
	var official, aur []string
	for _, p := range pkgs {
		if p.Repo == "aur" {
			aur = append(aur, p.Name)
		} else {
			official = append(official, p.Repo+"/"+p.Name)
		}
	}

	var inst map[string]bool
	var offDates, aurDates map[string]time.Time
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); inst = installedSet() }()
	go func() { defer wg.Done(); offDates = fetchOfficialDates(official) }()
	go func() { defer wg.Done(); aurDates = fetchAURDates(aur) }()
	wg.Wait()

	for i := range pkgs {
		p := &pkgs[i]
		p.Installed = inst[p.Name]
		if p.Repo == "aur" {
			p.Updated = aurDates[p.Name]
		} else {
			p.Updated = offDates[p.Name]
		}
	}
}

func installedVersion(name string) string {
	out, err := exec.Command("pacman", "-Q", name).Output()
	if err != nil {
		return ""
	}
	f := strings.Fields(string(out))
	if len(f) < 2 {
		return ""
	}
	return f[1]
}

func isOutdated(installed, latest string) bool {
	out, err := exec.Command("vercmp", installed, latest).Output()
	if err != nil {
		return false
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	return err == nil && n < 0
}

// requiredBy: bu paketi silersek hangi kurulu paketler bozulur (pacman -Qi -> Required By).
func requiredBy(name string) []string {
	out, err := exec.Command("pacman", "-Qi", name).Output()
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "Required By" {
			continue
		}
		v := strings.TrimSpace(val)
		if v == "" || v == "None" {
			return nil
		}
		return strings.Fields(v)
	}
	return nil
}
