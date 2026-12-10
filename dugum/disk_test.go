package dugum

import (
	"os"
	"path/filepath"
	"testing"

	"vektordeposu/vektor"
)

func TestDiskDosyaBoyutu(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	metin := "Merhaba"
	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, metin, v); err != nil {
		t.Fatal(err)
	}

	m, err := os.Stat(filepath.Join(klasor, "metin.dat"))
	if err != nil {
		t.Fatal(err)
	}

	if m.Size() != int64(16+len(metin)) {
		t.Fatal("Metin dosyasi boyutu hatali:", m.Size())
	}

	vb, err := os.Stat(filepath.Join(klasor, "vektor.dat"))
	if err != nil {
		t.Fatal(err)
	}

	if vb.Size() != 1544 {
		t.Fatal("Vektor dosyasi boyutu hatali:", vb.Size())
	}

	t.Log("Metin dosyasi:", m.Size(), "bayt")
	t.Log("Vektor dosyasi:", vb.Size(), "bayt")
}

func TestDiskKaydetGetir(t *testing.T) {
	depo, err := AcDiskDepo(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	v := make([]byte, vektor.Bayt)

	err = depo.Kaydet(1, "Merhaba dunya", v)
	if err != nil {
		t.Fatal(err)
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil {
		t.Fatal(err)
	}

	if !bulundu {
		t.Fatal("Kayit bulunamadi")
	}

	if metin != "Merhaba dunya" {
		t.Fatal("Metin hatali:", metin)
	}

	if depo.Sayi() != 1 {
		t.Fatal("Kayit sayisi hatali")
	}

	t.Log("Kaydet ve Getir testi basarili")
}

func TestDiskTekrarKaydet(t *testing.T) {
	depo, err := AcDiskDepo(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Ilk metin", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kaydet(1, "Ikinci metin", v); err != nil {
		t.Fatal(err)
	}

	if depo.Sayi() != 1 {
		t.Fatal("Ayni ID tekrar kaydedildi")
	}

	metin, bulundu, err := depo.Getir(1)

	if err != nil || !bulundu || metin != "Ilk metin" {
		t.Fatal("Ilk kayit korunamadi")
	}

	t.Log("Tekrar kaydetme testi basarili")
}

func TestDiskOlmayanID(t *testing.T) {
	depo, err := AcDiskDepo(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	_, bulundu, err := depo.Getir(999)

	if err != nil {
		t.Fatal(err)
	}

	if bulundu {
		t.Fatal("Olmayan kayit bulundu")
	}

	t.Log("Olmayan ID testi basarili")
}

func TestDiskHataliVektor(t *testing.T) {
	depo, err := AcDiskDepo(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	v := make([]byte, 100)

	err = depo.Kaydet(1, "Deneme", v)

	if err == nil {
		t.Fatal("Hatali vektor kabul edildi")
	}

	if depo.Sayi() != 0 {
		t.Fatal("Hatali kayit depoya eklendi")
	}

	t.Log("Hatali vektor testi basarili")
}

func TestDiskCRC(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Merhaba", v); err != nil {
		t.Fatal(err)
	}

	dosya, err := os.OpenFile(
		filepath.Join(klasor, "metin.dat"),
		os.O_RDWR,
		0644,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer dosya.Close()

	// Metnin ilk baytini bilerek bozuyoruz.
	if _, err := dosya.WriteAt([]byte("X"), 16); err != nil {
		t.Fatal(err)
	}

	_, _, err = depo.Getir(1)

	if err == nil {
		t.Fatal("Bozuk kayit tespit edilemedi")
	}

	t.Log("CRC32 testi basarili")
}
