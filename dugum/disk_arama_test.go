package dugum

import (
	"encoding/binary"
	"os"
	"testing"

	"vektordeposu/vektor"
)

func TestVektorleriAra(t *testing.T) {
	sorgu := make([]float32, vektor.Boyut)
	sorgu[0] = 1

	var veri []byte

	skorlar := []float32{0.6, 1.0, 0.8}

	for i, skor := range skorlar {
		v := make([]float32, vektor.Boyut)
		v[0] = skor

		kayit := make([]byte, aramaKayitBoyutu)

		binary.LittleEndian.PutUint64(
			kayit[:8], uint64(i+1),
		)

		copy(kayit[8:], vektor.Kodla(v))

		veri = append(veri, kayit...)
	}

	sonuclar, err := vektorleriAra(veri, sorgu, 2)

	if err != nil {
		t.Fatal(err)
	}

	if len(sonuclar) != 2 {
		t.Fatal("2 sonuc bekleniyordu")
	}

	if sonuclar[0].ID != 2 || sonuclar[1].ID != 3 {
		t.Fatal("Arama siralamasi hatali:", sonuclar)
	}

	t.Log("Arama testi basarili:", sonuclar)
}

func TestMmapArama(t *testing.T) {
	dosya, err := os.CreateTemp(t.TempDir(), "vektor-*.dat")
	if err != nil {
		t.Fatal(err)
	}
	defer dosya.Close()

	skorlar := []float32{0.4, 0.9, 0.7}

	for i, skor := range skorlar {
		v := make([]float32, vektor.Boyut)
		v[0] = skor

		kayit := make([]byte, aramaKayitBoyutu)

		binary.LittleEndian.PutUint64(
			kayit[:8], uint64(i+1),
		)

		copy(kayit[8:], vektor.Kodla(v))

		if _, err := dosya.Write(kayit); err != nil {
			t.Fatal(err)
		}
	}

	if err := dosya.Sync(); err != nil {
		t.Fatal(err)
	}

	veri, err := vektorEsle(dosya)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := vektorEslemeKaldir(veri); err != nil {
			t.Error(err)
		}
	}()

	sorgu := make([]float32, vektor.Boyut)
	sorgu[0] = 1

	sonuclar, err := vektorleriAra(veri, sorgu, 2)
	if err != nil {
		t.Fatal(err)
	}

	if len(sonuclar) != 2 {
		t.Fatal("2 sonuc bekleniyordu")
	}

	if sonuclar[0].ID != 2 || sonuclar[1].ID != 3 {
		t.Fatal("Mmap arama hatali:", sonuclar)
	}

	t.Log("Mmap arama basarili:", sonuclar)
}

func TestMmapYenile(t *testing.T) {
	dosya, err := os.CreateTemp(t.TempDir(), "vektor-*.dat")
	if err != nil {
		t.Fatal(err)
	}
	defer dosya.Close()

	// Ilk kaydi olustur.
	v1 := make([]float32, vektor.Boyut)
	v1[0] = 0.5

	kayit1 := make([]byte, aramaKayitBoyutu)
	binary.LittleEndian.PutUint64(kayit1[:8], 1)
	copy(kayit1[8:], vektor.Kodla(v1))

	if _, err := dosya.Write(kayit1); err != nil {
		t.Fatal(err)
	}

	veri, err := vektorEsle(dosya)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := vektorEslemeKaldir(veri); err != nil {
			t.Error(err)
		}
	}()

	// Ikinci kaydi olustur.
	v2 := make([]float32, vektor.Boyut)
	v2[0] = 0.9

	kayit2 := make([]byte, aramaKayitBoyutu)
	binary.LittleEndian.PutUint64(kayit2[:8], 2)
	copy(kayit2[8:], vektor.Kodla(v2))

	if _, err := dosya.Write(kayit2); err != nil {
		t.Fatal(err)
	}

	// Eslemeyi yenile.
	veri, err = vektorEslemeYenile(dosya, veri)
	if err != nil {
		t.Fatal(err)
	}

	if len(veri) != 2*aramaKayitBoyutu {
		t.Fatal("Mmap boyutu hatali:", len(veri))
	}

	sorgu := make([]float32, vektor.Boyut)
	sorgu[0] = 1

	sonuclar, err := vektorleriAra(veri, sorgu, 2)
	if err != nil {
		t.Fatal(err)
	}

	if len(sonuclar) != 2 {
		t.Fatal("2 sonuc bekleniyordu")
	}

	if sonuclar[0].ID != 2 || sonuclar[1].ID != 1 {
		t.Fatal("Remapping hatali:", sonuclar)
	}

	t.Log("Remapping basarili:", sonuclar)
}
