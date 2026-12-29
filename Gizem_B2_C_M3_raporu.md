# B2, C ve M3 – Gizem

# B2  Katalog yönetimi ve kalıcılık

Koordinatör, hangi kaydın hangi düğümlerde bulunduğunu katalogda tutuyor. Kayıtların içeriği koordinatörde değil, düğümlerde saklanıyor.

Katalog bilgilerini `katalog.log` dosyasına JSON satırları halinde ekledik. Örnek:

```json
{"tur":"shard","id":6,"dugumler":[1,3]}
{"tur":"kayit","id":42,"dugumler":[1,3]}
```

Yeterli sayıda düğümden onay geldikten sonra katalog dosyası `Sync()` ile diske senkronlanıyor ve ardından istemciye OK dönülüyor. Koordinatör yeniden açıldığında katalog dosyadan okunuyor. Dosyanın sonunda yarım kalmış bir satır varsa o satır temizleniyor.

Aynı ID ile eşzamanlı kayıt isteği geldiğinde tekrar kayıt oluşması engelleniyor. GET işlemi için kaydın bulunduğu düğümler katalogdan seçiliyor. Aramada da katalogda olmayan kayıtlar sonuçlara alınmıyor.

Kurtarma, eşzamanlı istek, eksik onay, yarım satır ve yazma hatası için yazılan 5 birim testi geçti.

## C Çökme testleri

Eren'in B1/B3 kodları ve `entegrasyon-a` dalı ile birleştirme yapıldı. Önce `go test -race ./...` çalıştırıldı. Düğüm ve koordinatör testleri geçti, race hatası çıkmadı.

Çökme testlerinde 5 düğüm, R=2 ve sahte embedder kullanıldı.

```bash
bash scripts/cokme-testi.sh T2
bash scripts/cokme-testi.sh T3
bash scripts/cokme-testi.sh T4
```


| T2 | 10.000 GET doğrulandı. Bir düğüm kapatıldıktan sonra 20 ASK sorgusunda aynı sonuçlar alındı. GEÇTİ. |
| T3 | Kayıt yükü sürerken 2. düğüm kapatılıp yeniden başlatıldı. OK alınan 10.000 kayıt yeniden doğrulandı. GEÇTİ. |
| T4 | Koordinatör yeniden başlatıldıktan sonra 5.000 eski kayıt ve 1 yeni kayıt doğrulandı. Ek yük altında çökmeden önce OK alınan 28 kayıt da kaybolmadı. GEÇTİ. |

T2'de betikteki 20 sabit sorgu kullanıldı; hocanın ayrı referans listesiyle ve fiziksel çok makineli T6 ortamında test yapılmadı.

## M3 – Sistem çağrıları

### Ölçüm ortamı

| Özellik | Bilgi |
|---|---|
| İşlemci | Intel Core i5-12450H |
| WSL mantıksal işlemci sayısı | 12 |
| Sistem | Ubuntu WSL2, x86_64 |
| Linux çekirdeği | 5.15.153.1-microsoft-standard-WSL2 |
| Docker Compose | v5.8.1 |
| Disk | Samsung MZVL8512HELU-00BTW NVMe SSD |
| Küme | 3 düğüm, R=3, sahte embedder |

Disk türünü Windows PowerShell'de `Get-PhysicalDisk` ile kontrol ettim. Deney Docker volume üzerinde çalıştı.

### Ölçümün yapılışı

```bash
bash scripts/gizem-m3.sh
```

İlk çalıştırmada Docker Compose'un hazır olma kontrolü takıldığı için betikte doğrudan `docker exec` kullanıldı. Daha sonra ölçüm 3 kez tamamlandı.

Her tekrarda:

- Boş bir küme başlatıldı.
- Birinci düğümde çalışan `dugum` süreci `strace -c -f` ile izlendi.
- 1.000 ADD isteği gönderildi.
- Ardından her biri 10 sonuç isteyen 100 ASK sorgusu çalıştırıldı.

M3'te R=3 kullanılmasının sebebi ölçülen düğümün 1.000 kaydın tamamını alması. İstekler tek eşzamanlı bağlantıyla gönderildi. Her tekrarda 1.000 OK alındı, üç düğümün her birinde 1.000 kayıt görüldü ve 100 ASK sorgusunun tamamı 3/3 cevaplandı.

### İstek süreleri

| İşlem ve metrik | 1. tekrar | 2. tekrar | 3. tekrar | Aritmetik ortalama |
|---|---:|---:|---:|---:|
| ADD (1.000 istek) — Toplam süre (sn) | 33,06 | 30,47 | 32,35 | 31,96 |
| ADD (1.000 istek) — Hız (istek/sn) | 30,30 | 32,80 | 30,90 | 31,33 |
| ADD (1.000 istek) — Ortalama gecikme (ms) | 33,05 | 30,47 | 32,35 | 31,96 |
| ASK (100 istek) — Toplam süre (sn) | 0,56 | 0,47 | 0,59 | 0,54 |
| ASK (100 istek) — Hız (istek/sn) | 179,90 | 214,10 | 169,20 | 187,73 |
| ASK (100 istek) — Ortalama gecikme (ms) | 5,55 | 4,66 | 5,90 | 5,37 |

Süre ve hız değerleri strace açıkken ölçüldü.

### Strace toplamları

| Aşama | 1. tekrar | 2. tekrar | 3. tekrar | Ortalama |
|---|---:|---:|---:|---:|
| Kaydet — Toplam çağrı | 85.726 | 89.525 | 88.378 | 87.876,33 |
| Kaydet — errors sütunu | 3.824 | 3.820 | 3.783 | 3.809,00 |
| Kaydet — strace toplam süre (sn) | 52,22 | 51,79 | 53,36 | 52,46 |
| Ara — Toplam çağrı | 6.056 | 6.236 | 5.631 | 5.974,33 |
| Ara — errors sütunu | 296 | 317 | 309 | 307,33 |
| Ara — strace toplam süre (sn) | 1,31 | 1,08 | 1,59 | 1,33 |

Strace'deki errors sütunu doğrudan başarısız ADD veya ASK sayısı değil. Ağ işlemlerindeki bazı çağrılar hata dönüp tekrar denenebiliyor. İstemci sonuçları ise her üç tekrarda başarılıydı. Strace toplam süresi birden fazla iş parçacığının sürelerini içerebildiği için istemci süresinden farklı olabilir.

### Sonuçların değerlendirilmesi

- Her üç kayıt deneyinde de 2.000 `fsync` çıktı. 1.000 kayıt için kayıt başına 2 çağrı var. Bu, düğümde metin ve vektör dosyalarının ayrı ayrı diske senkronlanmasıyla uyumlu. Arama kısmında fsync yoktu. Koordinatörün katalog dosyası bu ölçüme dahil değil.
- Kayıt sırasında ortalama 1.018,33 `mmap` ve 1.000 `munmap` çağrısı gördük. Vektör dosyası büyüdükçe bellek eşlemesinin yenilenmesiyle uyumlu. Arama sırasında ise ortalama 2 mmap çağrısı çıktı.
- Arama sırasında ortalama 2.002,33 `pread64` çağrısı çıktı. 100 sorgu için yaklaşık 20 çağrı/sorgu demek. Bu sayı 10 sonucun metinlerinin ofset üzerinden okunmasıyla uyumlu. Hangi dosyanın okunduğu strace özetinden kesin olarak belirlenemiyor.
- `write` ve `read` sayıları yalnızca disk işlemleri değil, ağ üzerinden yapılan işlemleri de içeriyor. `futex`, `epoll_pwait` ve `nanosleep` ise programın eşzamanlı çalışma ve bekleme işlemlerinden de kaynaklanabiliyor.

Ölçüm yalnızca bir düğümde yapıldı. Aramalar kayıt işleminden hemen sonra çalıştırıldı, yani ayrı bir soğuk önbellek testi yapılmadı.

### Sistem çağrısı sayıları

Tablodaki her satır için üç tekrarın ortalaması alındı. Çağrı bir tekrarda yoksa 0 olarak yazıldı.

#### Kaydet – 1.000 ADD

| Sistem çağrısı | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama | Genel işlev |
|---|---:|---:|---:|---:|---|
| `accept4` | 2 | 2 | 2 | 2,00 | Bağlantı kabul etme. |
| `clone` | 1 | 3 | 2 | 2,00 | İş parçacığı oluşturma. |
| `close` | 1 | 1 | 0 | 0,67 | Dosya veya soket kapatma. |
| `connect` | 2 | 2 | 0 | 1,33 | Bağlantı kurma. |
| `epoll_ctl` | 3 | 3 | 1 | 2,33 | Ağ olaylarının takibini ayarlama. |
| `epoll_pwait` | 7.561 | 7.561 | 7.514 | 7.545,33 | Ağ olaylarını bekleme. |
| `fstat` | 3.000 | 3.000 | 3.000 | 3.000,00 | Dosya bilgisi alma. |
| `fsync` | 2.000 | 2.000 | 2.000 | 2.000,00 | Dosyayı diske senkronlama. |
| `futex` | 14.702 | 14.519 | 14.769 | 14.663,33 | İş parçacıklarını bekletme/uyandırma. |
| `getpeername` | 2 | 2 | 0 | 1,33 | Bağlantının karşı adresini alma. |
| `getpid` | 721 | 604 | 697 | 674,00 | Süreç kimliğini alma. |
| `getsockname` | 3 | 3 | 1 | 2,33 | Soketin yerel adresini alma. |
| `getsockopt` | 14 | 14 | 4 | 10,67 | Soket seçeneklerini okuma. |
| `gettid` | 1 | 3 | 2 | 2,00 | İş parçacığı kimliğini alma. |
| `madvise` | 0 | 0 | 8 | 2,67 | Bellek kullanımıyla ilgili çekirdeğe bilgi verme. |
| `mmap` | 1.017 | 1.019 | 1.019 | 1.018,33 | Dosya veya belleği adres alanına eşleme. |
| `mprotect` | 2 | 6 | 4 | 4,00 | Bellek erişim izinlerini ayarlama. |
| `munmap` | 1.000 | 1.000 | 1.000 | 1.000,00 | Bellek eşlemesini kaldırma. |
| `nanosleep` | 42.500 | 46.928 | 45.304 | 44.910,67 | Kısa süre bekleme. |
| `openat` | 1 | 1 | 0 | 0,67 | Dosya açma. |
| `pread64` | 34 | 32 | 33 | 33,00 | Belirtilen ofsetten okuma. |
| `read` | 6.115 | 6.123 | 6.094 | 6.110,67 | Dosya veya soketten okuma. |
| `restart_syscall` | 1 | 1 | 1 | 1,00 | Kesilen bazı çağrıları yeniden başlatma. |
| `rseq` | 1 | 3 | 2 | 2,00 | CPU yerel işlemleri için iş parçacığı kaydı. |
| `rt_sigprocmask` | 6 | 18 | 12 | 12,00 | Sinyal maskesini değiştirme. |
| `rt_sigreturn` | 721 | 604 | 697 | 674,00 | Sinyal işleyicisinden dönme. |
| `sched_getaffinity` | 34 | 32 | 33 | 33,00 | Kullanılabilir işlemcileri sorgulama. |
| `sched_yield` | 467 | 329 | 408 | 401,33 | İşlemciyi diğer iş parçacıklarına bırakma. |
| `set_robust_list` | 1 | 3 | 2 | 2,00 | Robust futex listesi kaydı. |
| `setsockopt` | 10 | 10 | 6 | 8,67 | Soket seçeneklerini ayarlama. |
| `sigaltstack` | 2 | 6 | 4 | 4,00 | Alternatif sinyal yığını ayarlama. |
| `socket` | 2 | 2 | 0 | 1,33 | Soket oluşturma. |
| `tgkill` | 721 | 604 | 697 | 674,00 | İş parçacığına sinyal gönderme. |
| `write` | 5.078 | 5.087 | 5.062 | 5.075,67 | Dosyaya veya sokete yazma. |

#### Ara – 100 ASK

| Sistem çağrısı | Tekrar 1 | Tekrar 2 | Tekrar 3 | Ortalama | Genel işlev |
|---|---:|---:|---:|---:|---|
| `clone` | 1 | 1 | 0 | 0,67 | İş parçacığı oluşturma. |
| `epoll_pwait` | 602 | 621 | 583 | 602,00 | Ağ olaylarını bekleme. |
| `fstat` | 1.000 | 1.000 | 1.000 | 1.000,00 | Dosya bilgisi alma. |
| `futex` | 905 | 966 | 951 | 940,67 | İş parçacıklarını bekletme/uyandırma. |
| `getpid` | 3 | 5 | 7 | 5,00 | Süreç kimliğini alma. |
| `gettid` | 1 | 1 | 0 | 0,67 | İş parçacığı kimliğini alma. |
| `madvise` | 8 | 15 | 23 | 15,33 | Bellek kullanımıyla ilgili çekirdeğe bilgi verme. |
| `mmap` | 3 | 3 | 0 | 2,00 | Dosya veya belleği adres alanına eşleme. |
| `mprotect` | 2 | 2 | 0 | 1,33 | Bellek erişim izinlerini ayarlama. |
| `munmap` | 0 | 2 | 0 | 0,67 | Bellek eşlemesini kaldırma. |
| `nanosleep` | 656 | 738 | 198 | 530,67 | Kısa süre bekleme. |
| `pread64` | 2.002 | 2.002 | 2.003 | 2.002,33 | Belirtilen ofsetten okuma. |
| `read` | 571 | 574 | 567 | 570,67 | Dosya veya soketten okuma. |
| `restart_syscall` | 1 | 1 | 1 | 1,00 | Kesilen bazı çağrıları yeniden başlatma. |
| `rseq` | 1 | 1 | 0 | 0,67 | CPU yerel işlemleri için iş parçacığı kaydı. |
| `rt_sigprocmask` | 6 | 6 | 0 | 4,00 | Sinyal maskesini değiştirme. |
| `rt_sigreturn` | 3 | 5 | 7 | 5,00 | Sinyal işleyicisinden dönme. |
| `sched_getaffinity` | 2 | 2 | 3 | 2,33 | Kullanılabilir işlemcileri sorgulama. |
| `sched_yield` | 17 | 11 | 14 | 14,00 | İşlemciyi diğer iş parçacıklarına bırakma. |
| `set_robust_list` | 1 | 1 | 0 | 0,67 | Robust futex listesi kaydı. |
| `sigaltstack` | 2 | 2 | 0 | 1,33 | Alternatif sinyal yığını ayarlama. |
| `tgkill` | 3 | 5 | 7 | 5,00 | İş parçacığına sinyal gönderme. |
| `write` | 266 | 272 | 267 | 268,33 | Dosyaya veya sokete yazma. |

### Ölçüm dosyaları

Ham ölçümler `kaydet-1/2/3.txt`, `ara-1/2/3.txt`, ilgili `.log` dosyaları, `stats-once-*.txt`, `stats-sonra-*.txt`, `ortalama.tsv` ve `makine.txt` içinde. Çökme testi çıktıları da `T2-sonuc.txt`, `T3-sonuc.txt` ve `T4-sonuc.txt` dosyalarında saklandı.
