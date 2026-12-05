# APM — Atomic Package Manager

Arch Linux için Go ile yazılmış etkileşimli bir `pacman` ve AUR yardımcısıdır. Paket arama, seçim, kurulum, güncelleme ve kaldırma işlemlerini terminal arayüzünde bir araya getirir.

## Özellikler

- Resmî pacman depolarında paket arama ve sıralama
- `yay` veya `paru` kuruluysa AUR paketlerini de arama ve kurma
- Birden fazla paketi seçip toplu kurma veya kaldırma
- Paket açıklaması, popülerlik ve güncellik bilgilerini gösterme
- Güncelleme/kurulum ilerleme göstergesi
- İşlem geçmişi ve pacman/yay çıktısını görüntüleme
- Btrfs varsa işlem öncesi salt okunur sistem anlık görüntüsü oluşturma
- Türkçe ve İngilizce arayüz

## Gereksinimler

- Arch Linux veya pacman kullanan uyumlu bir dağıtım
- Go 1.21 veya üstü (kaynak koddan derlemek için)
- `pacman`
- AUR desteği için isteğe bağlı olarak `yay` ya da `paru`
- Yönetici yetkisi gereken işlemler için çalışır durumda `sudo`

APM’yi root olarak çalıştırma. Kurulum, kaldırma ve sistem güncelleme sırasında gerektiğinde `sudo` çağrılır. AUR paketleri AUR yardımcısı üzerinden kurulur.

## Derleme ve çalıştırma

```sh
go build -o apm .
./apm
```

İsteğe bağlı olarak ikili dosyayı `PATH` içindeki bir dizine kurabilirsin:

```sh
install -Dm755 apm ~/.local/bin/apm
```

## Kullanım

```sh
apm                 # Etkileşimli sistem güncelleme akışını başlatır
apm firefox         # firefox için paketleri arar, seçimden sonra kurar
apm firefox vlc     # Birden çok aramayı sırayla seçtirir ve seçilenleri işler
apm log             # İşlem geçmişini gösterir
apm log firefox     # firefox ile ilgili geçmiş kayıtlarını gösterir
```

Paket kaldırma, arama sonuçlarından zaten kurulu ve güncel paketi seçerek başlatılır; APM onay ister. Btrfs anlık görüntüsü oluşturulamazsa bu durum işlemi durdurmaz.

## Güvenlik ve davranış

APM paket yönetimi için yerel `pacman`, `sudo` ve varsa `yay`/`paru` komutlarını çalıştırır. Kurulum ve kaldırma komutlarında pacman/AUR yardımcısına `--noconfirm` gönderilir; paket seçimini APM arayüzünde onayladıktan sonra sistem değişikliği yapılır. Kullanmadan önce kodu gözden geçir.

## Lisans

GNU Genel Kamu Lisansı sürüm 2.0-only (GPL-2.0-only). Tam metin `LICENSE` dosyasındadır.
