package koordinator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGizemKatalogKurtarma(t *testing.T) {
	klasor := t.TempDir()
	k, err := katalogAc(klasor, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.shardKaydet(6, []uint32{1, 3}); err != nil {
		t.Fatal(err)
	}
	if err := k.ekle(context.Background(), 42, func() ([]uint32, error) {
		return []uint32{1, 3}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := k.dosya.Close(); err != nil {
		t.Fatal(err)
	}

	// Koordinatör tekrar açılıyor.
	k, err = katalogAc(klasor, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer k.dosya.Close()
	dugumler, ok := k.kopyalari(42)
	if !ok || !reflect.DeepEqual(dugumler, []uint32{1, 3}) || k.toplam() != 1 {
		t.Fatalf("kayıt geri yüklenmedi: %v %v", dugumler, ok)
	}
	harita, ok := k.shardDugumleri(6)
	if !ok || !reflect.DeepEqual(harita, []uint32{1, 3}) {
		t.Fatalf("shard haritası geri yüklenmedi: %v", harita)
	}
	dugumler[0] = 99
	dugumler, _ = k.kopyalari(42)
	if dugumler[0] != 1 {
		t.Fatal("dışarı dönen liste kataloğu değiştirdi")
	}
}

func TestGizemKatalogEszamanli(t *testing.T) {
	k, err := katalogAc(t.TempDir(), 2)
	if err != nil {
		t.Fatal(err)
	}
	defer k.dosya.Close()
	var yazma atomic.Int32
	var wg sync.WaitGroup
	sonuclar := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sonuclar <- k.ekle(context.Background(), 5, func() ([]uint32, error) {
				yazma.Add(1)
				return []uint32{1, 2}, nil
			})
		}()
	}
	wg.Wait()
	close(sonuclar)
	basari := 0
	for err := range sonuclar {
		if err == nil {
			basari++
		} else if !errors.Is(err, ErrVar) {
			t.Fatal(err)
		}
	}
	if basari != 1 || yazma.Load() != 1 || k.toplam() != 1 {
		t.Fatalf("başarı=%d, yazma=%d, toplam=%d", basari, yazma.Load(), k.toplam())
	}
}

func TestGizemKatalogEksikOnay(t *testing.T) {
	k, err := katalogAc(t.TempDir(), 2)
	if err != nil {
		t.Fatal(err)
	}
	defer k.dosya.Close()
	for _, eksik := range [][]uint32{{1}, {1, 1}} {
		err := k.ekle(context.Background(), 8, func() ([]uint32, error) {
			return eksik, nil
		})
		if !errors.Is(err, ErrYetersizKopya) || k.varMi(8) {
			t.Fatal("geçersiz onay katalogda göründü")
		}
	}
	// Başarısız işlemden sonra aynı id yeniden denenebilir.
	err = k.ekle(context.Background(), 8, func() ([]uint32, error) {
		return []uint32{1, 2}, nil
	})
	if err != nil || !k.varMi(8) {
		t.Fatalf("yeniden deneme başarısız: %v", err)
	}
}

func TestGizemKatalogYarimSatir(t *testing.T) {
	klasor := t.TempDir()
	k, err := katalogAc(klasor, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.ekle(context.Background(), 1, func() ([]uint32, error) {
		return []uint32{2, 3}, nil
	}); err != nil {
		t.Fatal(err)
	}
	bilgi, err := k.dosya.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.dosya.WriteString(`{"tur":"kayit","id":2,"dugumler":[`); err != nil {
		t.Fatal(err)
	}
	k.dosya.Close()
	k, err = katalogAc(klasor, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer k.dosya.Close()
	son, err := os.Stat(filepath.Join(klasor, "katalog.log"))
	if err != nil {
		t.Fatal(err)
	}
	if k.toplam() != 1 || k.varMi(2) || bilgi.Size() != son.Size() {
		t.Fatal("yarım satır doğru kesilmedi")
	}
}

func TestGizemKatalogYazmaHatasi(t *testing.T) {
	k, err := katalogAc(t.TempDir(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.dosya.Close(); err != nil {
		t.Fatal(err)
	}
	err = k.ekle(context.Background(), 9, func() ([]uint32, error) {
		return []uint32{1, 2}, nil
	})
	if err == nil || k.varMi(9) || k.toplam() != 0 {
		t.Fatal("katalog yazma hatasına rağmen kayıt görünür oldu")
	}
}
