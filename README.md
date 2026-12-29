# Dağıtık Vektör Deposu — Grup 07

**Ondokuz Mayıs Üniversitesi**

**Bilgisayar Mühendisliği**

**BİL313 – Sistem Programlama**

## Proje hakkında

Bu proje, metinlerin vektör temsillerini dağıtık bir küme üzerinde
saklayan ve benzerlik araması yapabilen bir vektör deposudur.

Proje kapsamında disk tabanlı kalıcı depolama, mmap ile vektör
arama, CRC32 doğrulaması, çökme sonrası kurtarma, shard tabanlı
veri dağıtımı ve kalıcı katalog yönetimi gerçekleştirilmiştir.

Düğümler arasındaki iletişim gRPC üzerinden sağlanmaktadır.
Kayıtlar birden fazla düğümde saklanarak düğüm arızalarına
karşı veri erişilebilirliği sağlanmaktadır.

## Proje ekibi

- Hazal Alakuş — Grup sözcüsü
- Begüm
- Eren
- Gizem

[Ödev metni](odev/ODEV-METNI.md) |
[Ödev akışı](odev/ODEV-AKISI.md)

## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki
  **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli
  (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request
  açılarak fork'un içinde **merge** edilmelidir. Şablon repoya
  (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59**
  yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan
  [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| | **Görev A:** disk tabanlı depolama ve vektör arama | `dugum/disk.go`, `dugum/disk_arama.go` | Tamamlandı |
| **Görev B:** shard koordinasyonu ve kalıcı katalog | `koordinator/yerlesim.go`, `koordinator/shard_eren.go`, `koordinator/katalog.go` | Tamamlandı |
| Çökme testleri | `scripts/cokme-testi.sh`, `scripts/cokme_testi.py` | T2, T3 ve T4 geçti |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## Mimari ve Tasarım Kararları

### Genel mimari

Sistem, bir koordinatör ve birden fazla depolama düğümünden
oluşmaktadır. İstemci koordinatöre TCP üzerinden bağlanırken,
koordinatör ile depolama düğümleri arasındaki iletişim gRPC
üzerinden gerçekleştirilmektedir.

Final yapılandırmasında 5 düğüm, 2 kopya, disk tabanlı
depolama ve shard tabanlı yerleşim kullanılmaktadır.

### Shard haritası ve yerleşim stratejisi

Sistemde 1024 mantıksal shard bulunmaktadır.
Her kaydın shard numarası `id % 1024` işlemiyle belirlenmektedir.

Kayıtların yerleştirilmesinde mevcut shard bilgileri ve
canlı düğümler dikkate alınmaktadır. Kayıtlar iki farklı
düğümde saklanmaktadır. Gerekli kopya sayısına ulaşılamaması
durumunda hata döndürülmektedir.

### Disk tabanlı depolama

Metinler `metin.dat`, vektörler ise `vektor.dat`
dosyasında saklanmaktadır.

Metin kayıtları ID, metin uzunluğu, CRC32 değeri ve
metin içeriğinden oluşmaktadır.

Vektör kayıtları ID ve 384 adet float32 değerinden
oluşmaktadır. Her vektör kaydı 1544 bayttır.

Önce metin dosyasına yazma ve fsync işlemi, ardından
vektör dosyasına yazma ve fsync işlemi yapılmaktadır.
Bu sıra veri kalıcılığı ve çökme sonrası tutarlılık
açısından önemlidir.

### mmap ile vektör arama

Vektör dosyası mmap kullanılarak prosesin sanal adres
alanına eşlenmektedir. Böylece arama sırasında dosyanın
tamamının ayrı bir kullanıcı alanı tamponuna kopyalanması
gerekmemektedir.

Yeni kayıtlarla dosya büyüdüğünde mevcut eşleme
kaldırılarak güncel dosya boyutuna göre yeniden
eşleme yapılmaktadır.

Eşzamanlı okuma ve yazma işlemlerinin güvenliği
RWMutex kullanılarak sağlanmaktadır.

### Çökme sonrası kurtarma

Metin kayıtlarının bütünlüğü CRC32 ile kontrol edilmektedir.
Eksik veya bozuk kayıtlar tespit edildiğinde dosyalar
Truncate işlemiyle sağlam kayıt sınırına getirilmektedir.

Metin ve vektör dosyaları arasındaki tutarlılık
kontrol edilerek yarım kalmış kayıtların sistemde
tutarsızlık oluşturması önlenmektedir.

### Kalıcı katalog yönetimi

Koordinatör, kayıtların hangi düğümlerde bulunduğunu
ve shard yerleşim bilgilerini `katalog.log` dosyasında
JSON tabanlı kayıtlar halinde saklamaktadır.

Katalog dosyası append modunda açılmakta ve yazma
işlemlerinden sonra fsync uygulanmaktadır.

Koordinatör yeniden başlatıldığında katalog dosyası
okunarak bilgiler yeniden oluşturulmaktadır.
Dosyanın sonunda yarım kalmış kayıt varsa bu kayıt
Truncate ile kaldırılmaktadır.

### Dağıtık arama (Scatter-Gather)

ASK sorgularında düğümlerden arama sonuçları toplanmaktadır.
Başarısız yanıtlar atlanmakta ve zaman aşımı kontrol
edilmektedir.

Aynı ID'ye sahip sonuçlar tekilleştirilmekte, en yüksek
skor korunmakta ve birleştirilen sonuçlardan en iyi K
kayıt seçilmektedir.

## Kurulum ve Çalıştırma

Proje Docker ve Docker Compose kullanılarak
çalıştırılmaktadır. Geliştirme ve test işlemlerinde
Windows üzerinde WSL2 (Ubuntu) ortamı kullanılmıştır.

### Proje yapılandırması

`.env` dosyasındaki ayarlar:

```env
DUGUM_SAYISI=5
DEPO=disk
EMBEDDER=model-embedder
```

`kume.conf` dosyasındaki yerleşim ayarları:

```env
KOPYA=2
YERLESIM=shard
```

Sistem beş depolama düğümü ile çalışacak şekilde
yapılandırılmıştır. Her kayıt iki farklı düğümde
saklanmaktadır. Verilerin kalıcılığı için disk tabanlı
depolama ve Docker volume'ları kullanılmaktadır.

Normal Docker çalıştırmasında gerçek embedding modeli,
otomatik çökme testlerinde ise sahte embedding modeli
kullanılmaktadır.

### Kullanılan portlar

| Port | Açıklama |
|---|---|
| 7000 | İstemci ile koordinatör arasındaki TCP iletişimi |
| 7001 | Düğümlerin koordinatöre katıldığı gRPC portu |
| 7100 | Depolama düğümlerinin gRPC portu |
| 8081 | Cevap üreten dil modelinin servis portu |

Aşağıdaki bölümlerde sistemin gereksinimleri,
başlatılması ve kullanım adımları açıklanmaktadır.

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden
  indirilmektedir (toplam ~2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli
başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam
göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek
sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.
Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi
kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`)
bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde
`.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms
harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden
derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için
en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır.
Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm
tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı
gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü
bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği
en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir
bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup
sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek
kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili
portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta,
bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu
basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de
düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından
oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve
7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı
kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP
kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres
verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör
`yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar
çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`,
`protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.


## Performans Ölçümleri (M1–M3)

### M1 — read ve mmap performans karşılaştırması

Tek düğümde 1.000.000 vektör üzerinde ASK 10 sorgusu çalıştırılmıştır. Her koşul için üç ölçüm alınmış ve ortalamaları hesaplanmıştır.

| Yöntem | Önbellek | Ortalama ASK 10 süresi (s) | Minor page fault | Major page fault |
|---|---|---:|---:|---:|
| read | Sıcak | 3.430 | 251636.67 | 0 |
| mmap | Sıcak | 0.310 | 1 | 0 |
| read | Soğuk | 1.353 | 251632.67 | 0 |
| mmap | Soğuk | 0.550 | 1144.33 | 1 |

**Sonuç ve yorum:**

Sıcak önbellekte mmap yöntemi read yönteminden yaklaşık 11 kat, soğuk önbellekte ise yaklaşık 2.46 kat daha hızlı sonuç vermiştir.

Read yönteminde dosyanın tamamı kullanıcı alanındaki belleğe okunurken mmap yönteminde dosya sanal bellek adres alanına eşlenmektedir. Böylece dosyanın tamamını ayrı bir kullanıcı alanı tamponuna kopyalama maliyeti azaltılmaktadır.

WSL2 ortamında bütün fiziksel önbellek katmanlarının tamamen temizlendiği garanti edilemediğinden soğuk önbellek sonuçları bu sınırlama dikkate alınarak değerlendirilmiştir. Read yönteminde major page fault sayısının sıfır olması diskten veri okunmadığı anlamına gelmemektedir.

Ayrıntılı ölçümler: [M1 ölçüm raporu](olcumler/begum/README.md)

### M2 — fsync yazma performansı

Her kayıtta fsync kullanılan ve kullanılmayan iki sürüm karşılaştırılmıştır.

| Tekrar | fsync var (Kaydet/sn) | fsync yok (Kaydet/sn) |
|---|---:|---:|
| 1 | 380.22 | 62168.61 |
| 2 | 373.44 | 62943.59 |
| 3 | 380.32 | 64772.93 |
| Ortalama | 377.99 | 63295.04 |

| Koşul | Ortalama süre (s) |
|---|---:|
| fsync var | 26.4576 |
| fsync yok | 0.1580 |

**Sonuç ve yorum:**

Fsync kullanılmayan sürüm yaklaşık 167 kat daha yüksek kayıt hızına ulaşmıştır.

Fsync kullanılan sürümde önce metin.dat dosyasına yazılmakta ve fsync çağrılmaktadır. Ardından vektor.dat dosyasına yazılmakta ve tekrar fsync çağrılmaktadır.

Fsync kullanılmadığında veriler işletim sisteminin sayfa önbelleğinde kalabilmektedir. Sistem çökmesi veya elektrik kesintisi durumunda henüz kalıcı depolamaya aktarılmamış veriler kaybolabilir.

Bu nedenle fsync kullanılmayan sürüm yalnızca performans karşılaştırması için kullanılmıştır. Teslim edilen proje kodunda fsync işlemleri korunmuştur.

Ayrıntılı ölçümler: [M2 ölçüm raporu](olcumler/hazal/README.md)

### M3 — Sistem çağrılarının incelenmesi

Bir düğümün 1.000 Kaydet ve 100 Ara isteğini işlerken yaptığı sistem çağrıları strace -c -f ile incelenmiştir.

| Sistem çağrısı | Kaydet ortalaması | Ara ortalaması |
|---|---:|---:|
| fstat | 3000 | 1000 |
| fsync | 2000 | 0 |
| futex | 12833.67 | 821.67 |
| mmap | 1023 | 2 |
| munmap | 1001 | 0 |
| pread64 | 10 | 2001.33 |
| read | 6039.33 | 519.67 |
| write | 5027 | 219 |

**Sonuç ve yorum:**

- fsync: Her Kaydet işleminde iki dosyanın senkronize edilmesi nedeniyle 1.000 kayıt için 2.000 çağrı yapılmıştır.
- mmap ve munmap: Vektör dosyasının büyümesi sırasında bellek eşlemesinin yenilenmesiyle ilişkilidir.
- pread64: Dosyanın belirli ofsetlerinden veri okumak için kullanılmaktadır.
- futex: Go çalışma zamanı ve eşzamanlılık mekanizmalarıyla ilişkilidir.
- read ve write: Dosya ve iletişim işlemleri sırasında kullanılmaktadır.
- fstat: Açık dosyaların boyut ve durum bilgilerinin alınmasıyla ilişkilidir.

Ara işlemi kalıcı veri yazmadığı için fsync çağrısı yapılmamıştır. Sistem çağrısı sayıları Go çalışma zamanı ve gRPC iletişiminin etkilerini de içermektedir.

Ayrıntılı ölçümler: [M3 ölçüm raporu](olcumler/gizem/README.md)

**Final doğrulaması (29.12.2026):**

Son entegrasyon ve Docker uyumluluk düzenlemelerinden sonra
M3 ölçümleri üç tekrar halinde yeniden gerçekleştirilmiştir.
Ölçüm betiği başarıyla tamamlanmıştır.

- [Final ölçüm dosyaları](olcumler/gizem/m3-final/)
- [Sistem çağrısı ortalamaları](olcumler/gizem/m3-final/ortalama.tsv)
- [Makine bilgileri](olcumler/gizem/m3-final/makine.txt)
- [B2, C ve M3 ayrıntılı raporu](Gizem_B2_C_M3_raporu.md)

## Test Sonuçları (T1–T5)

### T1 — Veri dağılımı ve yük dengesi

Test, 5 düğüm ve R=2 kopya ayarıyla gerçekleştirilmiştir. 10.000 ADD isteğinin tamamından OK yanıtı alınmıştır.

| Düğüm | Durum | Kayıt sayısı |
|---|---|---:|
| 1 | CANLI | 3994 |
| 2 | CANLI | 4003 |
| 3 | CANLI | 4004 |
| 4 | CANLI | 4004 |
| 5 | CANLI | 3995 |
| Toplam | | 20000 |

Beklenen toplam fiziksel kayıt sayısı:

10.000 × 2 = 20.000

Düğüm başına beklenen ortalama:

20.000 / 5 = 4000

%20 sapma sınırına göre kabul edilen aralık 3200–4800 kayıttır. Bütün düğümlerin kayıt sayıları bu aralıkta kalmıştır. En yüksek mutlak sapma %0,15 olarak hesaplanmıştır.

T1 koşulları, T2 testinin ön koşulu olarak doğrulanmıştır.

**T1: GEÇTİ**

### T2 — Düğüm çökmesi ve veri erişilebilirliği

T1 sonrasında üçüncü düğüm kill -9 ile durdurulmuştur. Kalan dört canlı düğüm üzerinden 10.000 GET isteğinin tamamının doğru metni döndürdüğü doğrulanmıştır.

Çökmeden önce ve sonra çalıştırılan 20 sabit ASK 10 sorgusunun sonuçları karşılaştırılmış ve aynı oldukları görülmüştür.

Test çıktısı:

```text
T1 toplam kayıt: 10000
T2: 10.000 GET ve 20 ASK doğrulandı.
T2: GECTI
```

**T2: GEÇTİ**

### T3 — Yazma sırasında düğüm çökmesi ve kurtarma

10.000 ADD isteği devam ederken ikinci düğüm kill -9 ile durdurulmuştur. Kümedeki canlı düğüm sayısının dörde düştüğü doğrulandıktan sonra durdurulan düğüm yeniden başlatılmıştır.

OK yanıtı alınan 10.000 kaydın tamamının doğru metni döndürdüğü doğrulanmıştır. Yeniden başlatılan düğümün kümeye katıldığı ve kayıt sayısını bildirdiği kontrol edilmiştir.

Test çıktısı:

```
T3: yük devam ederken düğüm 2 öldürülüyor.
T3: 10000 OK kaydı doğrulandı.
T3: GECTI
```

**T3: GEÇTİ**

### T4 — Koordinatör çökmesi ve kalıcı katalog kurtarma

5.000 kayıt eklendikten sonra koordinatör kill -9 ile durdurulmuş ve yeniden başlatılmıştır.

Kalıcı katalog üzerinden 5.000 eski kaydın tamamına erişilebildiği, tekrarlanan ID ile ADD isteğinin reddedildiği ve yeni kayıt eklenebildiği doğrulanmıştır.

B2 kapsamındaki ek kontrolde koordinatör, ADD yükü devam ederken de durdurulmuştur. Çökmeden önce OK yanıtı alınan 70 ek kaydın tamamının yeniden başlatma sonrasında erişilebilir olduğu doğrulanmıştır.

Test çıktısı:

```
T4: 5.000 eski kayıt ve 1 yeni kayıt doğrulandı.
B2: yük altında çökmeden önce alınan 70 ek OK doğrulandı.
T4: GECTI
```

**T4: GEÇTİ**

### T5 — Arama performansı

Tek düğümde 1.000.000 vektör üzerinde ASK 10 sorgusu üç kez çalıştırılmıştır.

| Tekrar | ASK 10 süresi (s) |
|---|---:|
| 1 | 0.40 |
| 2 | 0.28 |
| 3 | 0.29 |
| Ortalama | 0.323 |

Her sorguda 10 sonuç elde edilmiştir. Bütün ölçümler 2 saniyelik performans sınırının altında kalmıştır.

Ayrıntılı test sonuçları: [T5 ve M1 ölçüm raporu](olcumler/begum/README.md)

**T5: GEÇTİ**


## İş Bölümü — Grup 07

### Hazal Alakuş — Grup Sözcüsü

- A1: Disk tabanlı depolama, kayıt yazma ve okuma işlemleri.
- Dosya senkronizasyonu ve fsync işlemleri.
- DiskDepo bileşenlerinin entegrasyonu ve ortak testler.
- M2: fsync kullanılan ve kullanılmayan sürümlerin performans karşılaştırması.
- Final proje yapılandırması ve dalların birleştirilmesi.
- README düzenlenmesi, test sonuçlarının raporlanması ve teslim koordinasyonu.

### Begüm Ünsal

- A3: Vektör arama algoritmasının geliştirilmesi.
- mmap ve remapping işlemleri.
- Arama optimizasyonu ve sınır durum testleri.
- T5: Bir milyon vektör üzerinde arama performansı testi.
- M1: read ve mmap yöntemlerinin sıcak ve soğuk önbellek koşullarında karşılaştırılması.

### Eren Tavukcu

- B1: Shard dağıtımı ve yük dengesi.
- Paralel kayıt işlemleri ve R kopya yönetimi.
- Yedek düğüm seçimi.
- B3: Dağıtık sorgu yönetimi, kopyalar üzerinden veri erişimi ve scatter-gather arama işlemleri.

### Gizem

- B2: Kalıcı katalog yapısı ve koordinatör kurtarma işlemleri.
- Çökme testlerinin altyapısının hazırlanması.
- M3: strace ile sistem çağrılarının incelenmesi ve ölçüm sonuçlarının raporlanması.

### Ortak Çalışmalar

- Disk kurtarma ve veri tutarlılığı kontrolleri (A2).
- Bileşenlerin entegrasyonu.
- T1–T5 testlerinin doğrulanması.
- Proje dokümantasyonunun hazırlanması.
- T6 çok makineli laboratuvar demosuna hazırlık.