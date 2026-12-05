package main

import (
	"os/exec"
	"strings"
	"time"
)

// --------------------------------------------------------------- btrfs
//
// DENEYSEL: Bu kısım hiç test edilmedi. btrfs olmayan bir sistemde hiçbir
// şey yapmaz; btrfs olsa bile herhangi bir adımda hata olursa sessizce
// vazgeçer ve kurulum/güncelleme/silme işlemini engellemez.

func isBtrfsRoot() bool {
	out, err := exec.Command("findmnt", "-no", "FSTYPE", "/").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "btrfs"
}

// hasAutoSnapshot: sistemde snap-pac/snapper gibi pacman kancasıyla otomatik
// anlık görüntü alan bir araç kurulu mu?
func hasAutoSnapshot() bool {
	for _, pkg := range []string{"snap-pac", "snap-pac-grub", "timeshift-autosnap"} {
		if exec.Command("pacman", "-Qq", pkg).Run() == nil {
			return true
		}
	}
	return false
}

// takeSnapshot: btrfs ise /.apm-snapshots altında salt-okunur bir anlık görüntü alır.
// redundant=true ise sistemde zaten otomatik anlık görüntü alan bir araç var demektir;
// işlem bitince apm kendi görüntüsünü siler (bkz. deleteSnapshot).
func takeSnapshot(tag string) (path string, redundant bool) {
	if !isBtrfsRoot() {
		return "", false
	}
	redundant = hasAutoSnapshot()
	_ = exec.Command("sudo", "mkdir", "-p", "/.apm-snapshots").Run()
	path = "/.apm-snapshots/" + tag + "-" + time.Now().Format("20060102-150405")
	if err := exec.Command("sudo", "btrfs", "subvolume", "snapshot", "-r", "/", path).Run(); err != nil {
		return "", redundant
	}
	return path, redundant
}

func deleteSnapshot(path string) {
	if path == "" {
		return
	}
	_ = exec.Command("sudo", "btrfs", "subvolume", "delete", path).Run()
}
