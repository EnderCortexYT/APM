package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Dil sistem dilinden seçilir: Türkçe ise Türkçe, diğer her durumda İngilizce.
var lang = detectLang()

func detectLang() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		v := os.Getenv(k)
		if v == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(v), "tr") {
			return "tr"
		}
		return "en"
	}
	return "en"
}

var messages = map[string]map[string]string{
	"en": {
		"root":           "Don't run apm as root; it asks for sudo when needed.",
		"nohelper":       "Note: yay/paru not found, only the official repos will be searched.",
		"noresults":      "No results for '%s'.",
		"invalid":        "Invalid number.",
		"stale":          "This package hasn't been updated in over a year. Are you sure?",
		"aur_nohelper":   "This package is in the AUR but yay/paru isn't installed.",
		"remove_q":       "Remove this package?",
		"blocked":        "Can't remove it, these still need it:",
		"also_removed":   "Also removed (no longer needed):",
		"skipped":        "Skipped",
		"packs":          "Packs",
		"update_wait":    "Preparing update...",
		"up_to_date":     "System is up to date",
		"update_failed":  "Update failed",
		"press_enter":    "Press Enter to exit",
		"log_empty":      "No logs yet.",
		"sudo_fail":      "sudo could not be verified.",
		"selected_label": "Selected:",
	},
	"tr": {
		"root":           "apm'i root olarak çalıştırma; gerektiğinde sudo şifreni kendisi ister.",
		"nohelper":       "Not: yay/paru bulunamadı, sadece resmi depolarda aranacak.",
		"noresults":      "'%s' için sonuç bulunamadı.",
		"invalid":        "Geçersiz numara.",
		"stale":          "Bu paket bir yıldan beri güncelleme almıyor, emin misiniz?",
		"aur_nohelper":   "Bu paket AUR'da ama sistemde yay/paru yok.",
		"remove_q":       "Bu paket silinsin mi?",
		"blocked":        "Silinemez, bunlar hâlâ ona ihtiyaç duyuyor:",
		"also_removed":   "Birlikte silinecek (artık gerekmeyenler):",
		"skipped":        "Atlandı",
		"packs":          "Paket",
		"update_wait":    "Güncelleme hazırlanıyor...",
		"up_to_date":     "Sistem güncel",
		"update_failed":  "Güncelleme başarısız",
		"press_enter":    "Çıkmak için Enter",
		"log_empty":      "Henüz kayıt yok.",
		"sudo_fail":      "sudo doğrulanamadı.",
		"selected_label": "Seçilenler:",
	},
}

// T anahtarın geçerli dildeki metnini döndürür.
func T(key string) string {
	if m, ok := messages[lang][key]; ok {
		return m
	}
	if m, ok := messages["en"][key]; ok {
		return m
	}
	return key
}

// ynHint evet/hayır sorusunun sonundaki ipucu; büyük harf varsayılan cevaptır.
func ynHint(def bool) string {
	if lang == "tr" {
		if def {
			return "[E/h]"
		}
		return "[e/H]"
	}
	if def {
		return "[Y/n]"
	}
	return "[y/N]"
}

// timeAgo "5 mins ago" / "5 dk önce" biçiminde geçen süreyi yazar.
func timeAgo(t time.Time) string {
	d := time.Since(t)
	var n int
	var en, tr string
	switch {
	case d < time.Minute:
		n, en, tr = int(d.Seconds()), "secs", "sn"
	case d < time.Hour:
		n, en, tr = int(d.Minutes()), "mins", "dk"
	case d < 24*time.Hour:
		n, en, tr = int(d.Hours()), "hours", "saat"
	default:
		n, en, tr = int(d.Hours()/24), "days", "gün"
	}
	if lang == "tr" {
		return fmt.Sprintf("%d %s önce", n, tr)
	}
	return fmt.Sprintf("%d %s ago", n, en)
}
