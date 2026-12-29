# Öğrenci 1 – M2 Performans Ölçüm Raporu (Hazal)

## 1. Ölçümün amacı

DiskDepo içerisindeki Kaydet işleminin fsync kullanıldığında ve kullanılmadığında saniyede kaç kayıt gerçekleştirebildiği ölçülmüştür.

Her iki durumda da aynı test kodu kullanılmış, her tekrarda 10.000 kayıt eklenmiş ve ölçümler üç kez gerçekleştirilmiştir.

## 2. Test ortamı

- İşlemci: AMD Ryzen 7 7730U with Radeon Graphics
- Mantıksal işlemci sayısı: 16
- Mimari: amd64
- Çalışma ortamı: WSL2, Docker kullanılmadan
- Linux çekirdeği: 6.18.58.1-microsoft-standard-WSL2
- Go sürümü: 1.26.0
- Disk: /dev/sdf, 1 TB WSL sanal blok aygıtı
- Dosya sistemi: ext4
- Fiziksel disk türü: Doğrulanmadı
- Ölçüm tarihi: 29.12.2026
- Temel entegrasyon commit'i: 2ce9c9f

Varsayılan /tmp dizininin tmpfs üzerinde bulunduğu tespit edilmiştir. Disk performansını ölçebilmek için geçici test dosyaları TMPDIR ortam değişkeni kullanılarak ext4 dosya sistemi üzerinde oluşturulmuştur.

## 3. Ölçüm yöntemi

TestM2Kaydet fonksiyonu kullanılarak her tekrarda 10.000 adet benzersiz kayıt oluşturulmuştur. Toplam işlem süresi ölçülmüş ve saniyedeki Kaydet sayısı hesaplanmıştır.

Kullanılan komut:

```bash
TMPDIR="$HOME/m2-olcum/tmp" go test ./dugum -run '^TestM2Kaydet$' -v -count=3
```

Fsync kullanılan ölçümde üretim kodu değiştirilmemiştir.

Fsync kullanılmayan ölçüm için projenin ayrı bir kopyası oluşturulmuş ve yalnızca Kaydet fonksiyonunun başarılı yazma yolundaki metinDosya.Sync() ve vektorDosya.Sync() çağrıları kaldırılmıştır.

Kurtarma işlemleri, dosya biçimleri, CRC hesaplaması, mmap eşlemesinin yenilenmesi ve kilit mekanizmaları değiştirilmemiştir.

## 4. Ölçüm sonuçları

| Tekrar | Fsync var (Kaydet/sn) | Fsync yok (Kaydet/sn) |
|---|---:|---:|
| 1 | 380.22 | 62168.61 |
| 2 | 373.44 | 62943.59 |
| 3 | 380.32 | 64772.93 |
| Ortalama | 377.99 | 63295.04 |

| Koşul | Ortalama süre (s) |
|---|---:|
| Fsync var | 26.4576 |
| Fsync yok | 0.1580 |

Her iki koşulda da üç test başarıyla tamamlanmış ve kayıt sayıları doğrulanmıştır.

## 5. Sonuçların yorumlanması

Fsync kullanılmayan sürüm, saniyedeki ortalama Kaydet sayısına göre yaklaşık 167.45 kat daha yüksek işlem verimi sağlamıştır.

Fsync kullanılan sürümde her kayıt için önce metin.dat dosyasına yazılmakta ve fsync çağrılmakta, ardından vektor.dat dosyasına yazılmakta ve tekrar fsync çağrılmaktadır.

Bu senkronizasyon işlemleri yazma gecikmesini artırmaktadır.

Fsync kullanılmadığında yazılan veriler işletim sisteminin sayfa önbelleğinde kalabilmektedir. Bu nedenle yazma işlemleri daha hızlı tamamlanmaktadır.

Ancak fsync kullanılmayan sürümde sistem çökmesi veya elektrik kesintisi durumunda istemciye OK cevabı verilmiş kayıtların kaybolma riski bulunmaktadır. Bu durum projenin veri kalıcılığı gereksinimine aykırıdır.

Bu nedenle fsync kullanılmayan sürüm performans açısından daha hızlı olsa da teslim edilen üretim kodunda kabul edilemez.

Ölçümler WSL2 sanal disk ortamında gerçekleştirilmiştir. Elde edilen performans farkı donanıma, dosya sistemine ve önbellek davranışına bağlı olarak değişebilir.

## 6. Ham ölçümler ve yeniden üretilebilirlik

- fsync-var.log
- fsync-yok.log
- m2-fsync-yok.patch

Patch dosyası yalnızca performans ölçümü için yapılan geçici değişiklikleri içermektedir. Üretim koduna uygulanmamalıdır.

Asıl proje kodunda fsync işlemleri korunmuştur.

M2: TAMAMLANDI
