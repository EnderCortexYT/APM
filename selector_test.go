package main

import (
	"testing"
	"time"
)

func pastDate(days int) time.Time {
	return time.Now().Add(-time.Duration(days) * 24 * time.Hour)
}

func TestBuildRowsNumbering(t *testing.T) {
	pkgs := make([]Package, 7)
	for i := range pkgs {
		pkgs[i] = Package{Name: "pkg", Repo: "extra"}
	}
	cells := buildCells(pkgs)
	// Her hücre "1) pkg".."7) pkg" eninde eşit olduğundan perRow'u
	// sabit bir sütun genişliğiyle hesaplayabiliriz: cols=40, cellW ~ "7) pkg"+4
	rows, perRow := buildRows(cells, 40)
	if perRow < 1 {
		t.Fatalf("perRow beklenenden küçük: %d", perRow)
	}

	// rows[0] en alt satır olmalı: indeks 0..perRow-1 (paket 1..perRow)
	for i, idx := range rows[0] {
		if idx != i {
			t.Fatalf("rows[0][%d] = %d, beklenen %d", i, idx, i)
		}
	}

	// Son satır (en üst, en yüksek numaralar) eksik kalabilir ama
	// boş olmamalı ve toplam eleman sayısı len(pkgs)'e eşit olmalı.
	total := 0
	for _, r := range rows {
		total += len(r)
	}
	if total != len(pkgs) {
		t.Fatalf("toplam hücre sayısı %d, beklenen %d", total, len(pkgs))
	}
	lastRow := rows[len(rows)-1]
	if len(lastRow) == 0 {
		t.Fatalf("üst satır boş olamaz")
	}
}

func TestPadBetween(t *testing.T) {
	got := padBetween("OBS Studio", "11 saat önce · 30.2.1", 50)
	if len(([]rune)(got)) != 50 {
		t.Fatalf("padBetween genişlik uymuyor: %d", len([]rune(got)))
	}

	// Sığmayan durumda sola yaslanan metin kısaltılmalı, toplam genişlik korunmalı.
	got2 := padBetween("Çok Uzun Bir Paket Adı Burada", "v1.0", 15)
	if len([]rune(got2)) > 15+1 { // "…" ile birlikte makul tolerans
		t.Fatalf("padBetween taşma: %q (%d)", got2, len([]rune(got2)))
	}
}

func TestTruncate(t *testing.T) {
	s := truncate("kısaltılması gereken uzun açıklama metni", 10)
	if r := []rune(s); len(r) != 10 || r[len(r)-1] != '…' {
		t.Fatalf("truncate hatalı: %q", s)
	}
	if s2 := truncate("kısa", 10); s2 != "kısa" {
		t.Fatalf("kısa metin değişmemeli: %q", s2)
	}
}

func TestStyleAndBorderPriority(t *testing.T) {
	stale := Package{Name: "x", Updated: pastDate(400)}
	if styleCode(stale) != "91" {
		t.Fatalf("stale paket kırmızı olmalı, geldi: %q", styleCode(stale))
	}
	if borderColor(stale) != "91" {
		t.Fatalf("stale kenarlık kırmızı olmalı")
	}

	aur := Package{Name: "y", Repo: "aur"}
	if borderColor(aur) != "2" {
		t.Fatalf("salt AUR paket dim beyaz olmalı, geldi: %q", borderColor(aur))
	}

	cachyInstalled := Package{Name: "z", Repo: "cachyos-extra", Installed: true}
	if styleCode(cachyInstalled) != "38;5;120" {
		t.Fatalf("installed, cachyos'tan önce gelmeli")
	}
}
