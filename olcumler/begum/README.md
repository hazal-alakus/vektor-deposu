# Öğrenci 2 – A3, T5 ve M1 Raporu (Begüm)

## 1. Görev ve tasarım kararları

DiskDepo üzerinde mmap tabanlı brute-force vektör araması
geliştirilmiştir. Vektörler 384 boyutlu float32 dizileridir.
Her vektör kaydı ID dahil 1544 bayttır.

Benzerlik hesaplamasında iç çarpım kullanılmıştır.
Top-K seçiminde bütün sonuçları bellekte tutmak yerine
yalnızca en iyi K sonuç saklanmıştır. Ayrıca vektör
çözümlemesinde aynı geçici dizi tekrar kullanılmıştır.

Dosya büyüdüğünde önce yeni mmap eşlemesi oluşturulmuş,
ardından eski eşleme munmap ile kaldırılmıştır.

Ara işlemi RLock, Kaydet ve eşleme yenileme işlemleri Lock
altında gerçekleştirilmektedir. Arama sonuçlarının metinleri,
tekrar kilit alınmadan getirKilitli fonksiyonuyla okunmaktadır.

## 2. Test ortamı

- İşlemci: Intel Core i9-14900HX
- Mantıksal işlemci sayısı: 32
- WSL2 RAM: 7.6 GiB
- Swap: 2 GiB
- Mimari: x86_64
- Linux çekirdeği: 6.18.58.1
- Go sürümü: 1.26.0
- Disk: /dev/sdd, 1 TB WSL sanal blok aygıtı
- Fiziksel disk türü: Doğrulanmadı
- Çalışma ortamı: WSL2, Docker kullanılmadan
- Ölçüm tarihi: 27.12.2026
- Temel entegrasyon commit'i: 0271d5e
- Vektör sayısı: 1.000.000
- Vektör dosyasının boyutu: 1.544.000.000 bayt

Test dosyaları aşağıdaki komutlarla hazırlanmıştır:

```bash
go run ./cmd/vektoruret ~/vektor-performans/vektor.dat 1000000

python3 scripts/t5-hazirla.py \
  ~/vektor-performans/vektor.dat ~/t5-depo
```

## 3. İşlevsel testler

```bash
go test ./dugum -v -count=1
go test -race ./dugum -v -count=1
go test ./... -count=1
```

24 işlevsel test başarıyla geçmiştir.
Race detector çalıştırıldığında veri yarışı raporlanmamıştır.
Bir milyon vektör testi ayrıca çalıştırılmış ve geçmiştir.

## 4. T5 performans testi

Tek disk düğümü ve deterministik sahte-embedder kullanılmıştır.
Test koordinatörünün kataloğu sentetik kayıtların ID'leriyle
önceden doldurulmuştur. Üretim kodu değiştirilmemiştir.

Sıcak önbellekte, bir hazırlık sorgusunun ardından ölçüm
üç kez tekrarlanmıştır.

```bash
time -p bash scripts/sor.sh \
  "ASK 10 deneme sorgusu" 127.0.0.1 17000
```

| Tekrar | ASK 10 süresi (s) |
|---|---:|
| 1 | 0.40 |
| 2 | 0.28 |
| 3 | 0.29 |
| Ortalama | 0.323 |

Her sorguda 10 sonuç elde edilmiştir.
Bütün süreler 2 saniyenin altında kalmıştır.

T5: GECTI

Sonuç ID sıralaması:
856222, 886782, 362648, 674572, 623112,
211584, 375555, 269589, 403823, 775708.

## 5. M1 performans ölçümleri

Read yönteminde vektör dosyası os.ReadFile ile okunmuştur.
Mmap yönteminde dosya bellek adres alanına eşlenmiştir.
Her iki yöntemde de aynı arama algoritması kullanılmıştır.

Soğuk önbellek deneylerinde mevcut eşleme kaldırılmış
ve FADV_DONTNEED uygulanmıştır.

Düğüm içi page fault değerleri getrusage ile ölçülmüştür.

### Uçtan uca ASK 10 süreleri

| Koşul | Test 1 (s) | Test 2 (s) | Test 3 (s) | Ortalama (s) |
|---|---:|---:|---:|---:|
| Sıcak read | 1.60 | 6.55 | 2.14 | 3.430 |
| Sıcak mmap | 0.31 | 0.29 | 0.33 | 0.310 |
| Soğuk read | 1.30 | 1.57 | 1.19 | 1.353 |
| Soğuk mmap | 0.57 | 0.55 | 0.53 | 0.550 |

### Düğüm içi ölçüm ortalamaları

| Koşul | Süre (s) | Minor fault | Major fault |
|---|---:|---:|---:|
| Sıcak read | 3.416 | 251636.67 | 0 |
| Sıcak mmap | 0.304 | 1 | 0 |
| Soğuk read | 1.342 | 251632.67 | 0 |
| Soğuk mmap | 0.541 | 1144.33 | 1 |

## 6. Sonuçların yorumlanması

Mmap yöntemi uçtan uca ASK süresine göre sıcak önbellekte
yaklaşık 11.06 kat, soğuk önbellekte 2.46 kat daha hızlıdır.

Mmap, dosyanın tamamını kullanıcı belleğine kopyalama
gereksinimini ortadan kaldırdığı için daha düşük bellek
tahsisi ve page fault maliyeti gözlemlenmiştir.

Sıcak read testinde 6.55 saniyelik yüksek bir değer
ölçülmüştür. Sistem yükü ve bellek yönetimi olası nedenlerdir,
ancak kesin neden doğrulanmamıştır. Ölçüm ortalamadan
çıkarılmamıştır.

Read yönteminde major fault değerinin sıfır olması,
diskten hiç veri okunmadığı anlamına gelmemektedir.

WSL2 ortamındaki bütün fiziksel önbellek katmanlarının
tamamen temizlendiği garanti edilmemektedir.

## 7. Ham ölçümler ve yeniden üretilebilirlik

Ham düğüm günlükleri:

- m1-read-0.log
- m1-mmap-0.log
- m1-read-1.log
- m1-mmap-1.log

t5-m1.patch dosyası, 0271d5e commit'i üzerinde geçici
test ortamında yapılan değişiklikleri içermektedir.

T5 için yalnızca koordinatörün test kataloğu değişikliği,
M1 için ayrıca disk ölçüm değişikliği uygulanmıştır.

M1 düğümü M1_MOD=read veya M1_MOD=mmap ve
M1_SOGUK=0 veya M1_SOGUK=1 ortam değişkenleriyle
başlatılmıştır. Her koşulda 1 hazırlık ve 3 ölçüm sorgusu
çalıştırılmıştır.

Patch yalnızca ölçüm amaçlıdır ve üretim koduna
uygulanmamalıdır.