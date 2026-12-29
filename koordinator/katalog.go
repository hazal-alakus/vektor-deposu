package koordinator

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// Katalogda metin veya vektör değil, yalnızca kayıt ve düğüm kimlikleri tutulur.
// Her log satırı ya onaylanan bir kayıt ya da shard haritası güncellemesidir.
type katalogSatiri struct {
	Tur      string   `json:"tur"`
	ID       uint64   `json:"id"`
	Dugumler []uint32 `json:"dugumler"`
}

type kaliciKatalog struct {
	mu          sync.RWMutex
	dosya       *os.File
	kopya       int
	kayitlar    map[uint64][]uint32
	shardlar    map[uint64][]uint32
	bekleyen    map[uint64]chan struct{}
	yazmaHatasi error
}

func katalogAc(klasor string, kopya int) (*kaliciKatalog, error) {
	if kopya < 1 {
		return nil, fmt.Errorf("geçersiz kopya sayısı: %d", kopya)
	}
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(klasor, "katalog.log"), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	k := &kaliciKatalog{
		dosya: f, kopya: kopya,
		kayitlar: make(map[uint64][]uint32),
		shardlar: make(map[uint64][]uint32),
		bekleyen: make(map[uint64]chan struct{}),
	}
	if err := k.yukle(); err != nil {
		f.Close()
		return nil, err
	}
	// Yeni oluşturulan dosyanın dizin kaydını da diske aktar (Linux/WSL).
	dizin, err := os.Open(klasor)
	if err == nil {
		err = dizin.Sync()
		dizin.Close()
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return k, nil
}

func (k *kaliciKatalog) gecerliDugumler(dugumler []uint32) bool {
	if len(dugumler) != k.kopya {
		return false
	}
	gorulen := make(map[uint32]bool)
	for _, id := range dugumler {
		if id == 0 || gorulen[id] {
			return false
		}
		gorulen[id] = true
	}
	return true
}

// Sonunda satır sonu olmayan kayıt, yarım yazılmış kabul edilir.
func (k *kaliciKatalog) yukle() error {
	if _, err := k.dosya.Seek(0, io.SeekStart); err != nil {
		return err
	}
	okuyucu := bufio.NewReader(k.dosya)
	var ofset int64
	for {
		satir, err := okuyucu.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			if len(satir) != 0 {
				if err := k.dosya.Truncate(ofset); err != nil {
					return err
				}
				return k.dosya.Sync()
			}
			return nil
		}
		if err != nil {
			return err
		}
		var s katalogSatiri
		if err := json.Unmarshal(satir, &s); err != nil {
			return fmt.Errorf("katalog bozuk (ofset %d): %w", ofset, err)
		}
		if !k.gecerliDugumler(s.Dugumler) {
			return fmt.Errorf("katalogda geçersiz düğüm listesi (ofset %d)", ofset)
		}
		switch s.Tur {
		case "kayit":
			if _, varMi := k.kayitlar[s.ID]; varMi {
				return fmt.Errorf("katalogda tekrarlanan kayıt: %d", s.ID)
			}
			k.kayitlar[s.ID] = s.Dugumler
		case "shard":
			k.shardlar[s.ID] = s.Dugumler
		default:
			return fmt.Errorf("bilinmeyen katalog satırı: %q", s.Tur)
		}
		ofset += int64(len(satir))
	}
}

// mu yazma kilidi tutulurken çağrılır. Başarısız yazma sonraki kayıtları bozmamalı.
func (k *kaliciKatalog) logaEkle(s katalogSatiri) error {
	if k.yazmaHatasi != nil {
		return k.yazmaHatasi
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	bilgi, err := k.dosya.Stat()
	if err != nil {
		return err
	}
	n, err := k.dosya.Write(b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = k.dosya.Sync()
	}
	if err != nil {
		// Yarım yazmayı geri al; bu da başarısızsa sonraki ADD'leri kabul etme.
		geri := k.dosya.Truncate(bilgi.Size())
		if geri == nil {
			geri = k.dosya.Sync()
		}
		if geri != nil {
			k.yazmaHatasi = fmt.Errorf("katalog yazılamıyor: %w", geri)
		}
		return err
	}
	return nil
}

// Aynı id üzerinde yalnızca bir ADD düğümlere yazabilir. Başka id'ler
// paralel ilerler; ağ çağrıları sırasında katalog kilidi tutulmaz.
func (k *kaliciKatalog) ekle(ctx context.Context, id uint64, dugumlereYaz func() ([]uint32, error)) error {
	for {
		k.mu.Lock()
		if _, varMi := k.kayitlar[id]; varMi {
			k.mu.Unlock()
			return ErrVar
		}
		if k.yazmaHatasi != nil {
			err := k.yazmaHatasi
			k.mu.Unlock()
			return err
		}
		if bekle, varMi := k.bekleyen[id]; varMi {
			k.mu.Unlock()
			select {
			case <-bekle:
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err := ctx.Err(); err != nil {
			k.mu.Unlock()
			return err
		}
		k.bekleyen[id] = make(chan struct{})
		k.mu.Unlock()
		break
	}
	defer func() {
		k.mu.Lock()
		close(k.bekleyen[id])
		delete(k.bekleyen, id)
		k.mu.Unlock()
	}()

	dugumler, err := dugumlereYaz()
	if err != nil {
		return err
	}
	if !k.gecerliDugumler(dugumler) {
		return ErrYetersizKopya
	}

	k.mu.Lock()
	defer k.mu.Unlock()
	// Önce log + fsync, sonra bellek kataloğu. Bu sırada GET/ASK bekler.
	s := katalogSatiri{Tur: "kayit", ID: id, Dugumler: dugumler}
	if err := k.logaEkle(s); err != nil {
		return err
	}
	k.kayitlar[id] = append([]uint32(nil), dugumler...)
	return nil
}

func (k *kaliciKatalog) kopyalari(id uint64) ([]uint32, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	dugumler, ok := k.kayitlar[id]
	return append([]uint32(nil), dugumler...), ok
}

func (k *kaliciKatalog) varMi(id uint64) bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	_, ok := k.kayitlar[id]
	return ok
}

func (k *kaliciKatalog) toplam() int {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return len(k.kayitlar)
}

// Shard haritası için de son durum logdan geri yüklenir.
// Eren'in yerleşim algoritması shard kimliğini ve hedef düğümleri belirler.
func (k *kaliciKatalog) shardKaydet(shard uint64, dugumler []uint32) error {
	if !k.gecerliDugumler(dugumler) {
		return ErrYetersizKopya
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	eski := k.shardlar[shard]
	ayni := len(eski) == len(dugumler)
	for i := range eski {
		if !ayni || eski[i] != dugumler[i] {
			ayni = false
			break
		}
	}
	if ayni {
		return nil
	}
	if err := k.logaEkle(katalogSatiri{Tur: "shard", ID: shard, Dugumler: dugumler}); err != nil {
		return err
	}
	k.shardlar[shard] = append([]uint32(nil), dugumler...)
	return nil
}

func (k *kaliciKatalog) shardDugumleri(shard uint64) ([]uint32, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	dugumler, ok := k.shardlar[shard]
	return append([]uint32(nil), dugumler...), ok
}
