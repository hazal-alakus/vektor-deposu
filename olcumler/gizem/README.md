# M3 – Sistem Çağrısı Ölçümleri

## Ölçüm Ortamı

- Ölçüm tarihi: 29.12.2026
- Ortam: WSL Ubuntu ve Docker Desktop
- Düğüm sayısı: 3
- Kopya sayısı (R): 3
- Yerleşim: shard
- Depo türü: disk
- Embedder: sahte-embedder
- Tekrar sayısı: 3

## Ölçüm Yöntemi

Ölçümler `scripts/gizem-m3.sh` kullanılarak gerçekleştirildi. Her tekrarda temiz bir test kümesi oluşturuldu.

Her ölçümde 1000 kayıt ekleme ve k=10 olacak şekilde 100 arama işlemi gerçekleştirildi. Birinci düğümün sistem çağrıları `strace -c -f` ile ölçüldü.

Her tekrar sonunda üç düğümün de canlı olduğu ve her düğümde 1000 kayıt bulunduğu doğrulandı.

## Ölçüm Sonuçları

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

Tablodaki değerler birinci düğümde gerçekleştirilen üç ölçümün ortalamasıdır.

## Sonuçların Değerlendirilmesi

Kayıt ekleme sırasında 2000 fsync çağrısı gözlemlenmiştir. Bu sonuç, her kayıt için metin ve vektör dosyalarının ayrı ayrı senkronize edilmesiyle uyumludur.

Kayıt ekleme sırasında mmap ve munmap çağrılarının yüksek olması, vektör dosyası büyüdükçe bellek eşlemesinin yenilenmesiyle ilişkilidir.

Arama sırasında mmap çağrılarının düşük olması, mevcut bellek eşlemesinin yeniden kullanılmasıyla uyumludur. pread64 çağrıları ise arama sonuçlarına ait metinlerin okunmasıyla ilişkilidir.

Arama işlemlerinde fsync çağrısı gözlemlenmemiştir.

Futex çağrıları, Go çalışma zamanının senkronizasyon ve kilit mekanizmalarıyla ilişkilidir.

## Script Düzenlemesi

WSL ortamında STATS kontrolünün takılması nedeniyle timeout komutuna zorunlu sonlandırma süresi ve standart giriş yönlendirmesi eklenmiştir.

Düzenleme sonrasında üç ölçüm de başarıyla tamamlanmıştır.

## Sonuç Dosyaları

- `makine.txt`: Ölçüm ortamı bilgileri
- `ortalama.tsv`: Sistem çağrılarının ortalamaları
- `kaydet-*.txt`: Kayıt ekleme strace sonuçları
- `ara-*.txt`: Arama strace sonuçları
- `kaydet-*.log`: Kayıt ekleme işlem logları
- `ara-*.log`: Arama işlem logları
- `stats-once-*.txt`: Ölçüm öncesi küme durumu
- `stats-sonra-*.txt`: Ölçüm sonrası küme durumu

Ölçümler entegrasyon aşamasında Hazal tarafından çalıştırılmış ve doğrulanmıştır.
