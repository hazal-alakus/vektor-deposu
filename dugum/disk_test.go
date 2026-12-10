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

func TestDiskYenidenAcma(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Birinci metin", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kaydet(2, "Ikinci metin", v); err != nil {
		t.Fatal(err)
	}

	// Depoyu kapat.
	if err := depo.Kapat(); err != nil {
		t.Fatal(err)
	}

	// Ayni depoyu yeniden ac.
	depo, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	if depo.Sayi() != 2 {
		t.Fatal("Kayit sayisi hatali:", depo.Sayi())
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil || !bulundu || metin != "Birinci metin" {
		t.Fatal("Birinci kayit kurtarilamadi")
	}

	metin, bulundu, err = depo.Getir(2)
	if err != nil || !bulundu || metin != "Ikinci metin" {
		t.Fatal("Ikinci kayit kurtarilamadi")
	}

	t.Log("Yeniden acma ve kurtarma testi basarili")
}

func TestDiskYarimMetin(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Saglam metin", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kapat(); err != nil {
		t.Fatal(err)
	}

	// Dosyanin sonuna bilerek yarim kayit ekle.
	dosya, err := os.OpenFile(
		filepath.Join(klasor, "metin.dat"),
		os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := dosya.Write([]byte{1, 2, 3, 4, 5}); err != nil {
		dosya.Close()
		t.Fatal(err)
	}

	if err := dosya.Close(); err != nil {
		t.Fatal(err)
	}

	// Depoyu yeniden ac ve kurtarmayi baslat.
	depo, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	if depo.Sayi() != 1 {
		t.Fatal("Kayit sayisi hatali")
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil || !bulundu || metin != "Saglam metin" {
		t.Fatal("Saglam kayit kurtarilamadi")
	}

	bilgi, err := os.Stat(
		filepath.Join(klasor, "metin.dat"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if bilgi.Size() != int64(16+len("Saglam metin")) {
		t.Fatal("Yarim kayit temizlenmedi")
	}

	t.Log("Yarim metin kurtarma testi basarili")
}

func TestDiskBozukCRC(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Saglam", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kaydet(2, "Bozuk", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kapat(); err != nil {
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

	// Ikinci kaydin metnini bilerek boz.
	ofset := int64(16 + len("Saglam") + 16)

	if _, err := dosya.WriteAt([]byte("X"), ofset); err != nil {
		dosya.Close()
		t.Fatal(err)
	}

	if err := dosya.Close(); err != nil {
		t.Fatal(err)
	}

	// Depoyu yeniden ac.
	depo, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	if depo.Sayi() != 1 {
		t.Fatal("Kayit sayisi hatali")
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil || !bulundu || metin != "Saglam" {
		t.Fatal("Saglam kayit kurtarilamadi")
	}

	_, bulundu, err = depo.Getir(2)
	if err != nil || bulundu {
		t.Fatal("Bozuk kayit temizlenmedi")
	}

	bilgi, err := os.Stat(
		filepath.Join(klasor, "vektor.dat"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if bilgi.Size() != 1544 {
		t.Fatal("Bozuk kaydin vektoru temizlenmedi")
	}

	t.Log("Bozuk CRC kurtarma testi basarili")
}

func TestDiskYarimVektor(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Saglam", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kaydet(2, "Yarim", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kapat(); err != nil {
		t.Fatal(err)
	}

	// Ikinci vektor kaydini bilerek yarim birak.
	yol := filepath.Join(klasor, "vektor.dat")

	if err := os.Truncate(yol, 1544+100); err != nil {
		t.Fatal(err)
	}

	// Depoyu yeniden ac.
	depo, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	if depo.Sayi() != 1 {
		t.Fatal("Kayit sayisi hatali")
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil || !bulundu || metin != "Saglam" {
		t.Fatal("Saglam kayit kurtarilamadi")
	}

	_, bulundu, err = depo.Getir(2)
	if err != nil || bulundu {
		t.Fatal("Yarim kayit temizlenmedi")
	}

	bilgi, err := os.Stat(yol)
	if err != nil {
		t.Fatal(err)
	}

	if bilgi.Size() != 1544 {
		t.Fatal("Yarim vektor temizlenmedi")
	}

	t.Log("Yarim vektor kurtarma testi basarili")
}

func TestDiskIDTutarliligi(t *testing.T) {
	klasor := t.TempDir()

	depo, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}

	v := make([]byte, vektor.Bayt)

	if err := depo.Kaydet(1, "Birinci", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kaydet(2, "Ikinci", v); err != nil {
		t.Fatal(err)
	}

	if err := depo.Kapat(); err != nil {
		t.Fatal(err)
	}

	// Ikinci vektorun ID degerini bilerek boz.
	dosya, err := os.OpenFile(
		filepath.Join(klasor, "vektor.dat"),
		os.O_RDWR,
		0644,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := dosya.WriteAt(
		[]byte{99, 0, 0, 0, 0, 0, 0, 0},
		1544,
	); err != nil {
		dosya.Close()
		t.Fatal(err)
	}

	if err := dosya.Close(); err != nil {
		t.Fatal(err)
	}

	// Depoyu yeniden ac.
	depo, err = AcDiskDepo(klasor)
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	if depo.Sayi() != 1 {
		t.Fatal("Kayit sayisi hatali")
	}

	metin, bulundu, err := depo.Getir(1)
	if err != nil || !bulundu || metin != "Birinci" {
		t.Fatal("Saglam kayit kurtarilamadi")
	}

	_, bulundu, err = depo.Getir(2)
	if err != nil || bulundu {
		t.Fatal("Tutarsiz kayit temizlenmedi")
	}

	bilgi, err := os.Stat(
		filepath.Join(klasor, "vektor.dat"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if bilgi.Size() != 1544 {
		t.Fatal("Tutarsiz vektor temizlenmedi")
	}

	t.Log("ID tutarliligi testi basarili")
}
