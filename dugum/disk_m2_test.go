package dugum

import (
	"testing"
	"time"

	"vektordeposu/vektor"
)

func TestM2Kaydet(t *testing.T) {
	const adet = 10000

	depo, err := AcDiskDepo(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer depo.Kapat()

	v := make([]byte, vektor.Bayt)
	metin := "M2 performans olcum kaydi"

	baslangic := time.Now()

	for i := 1; i <= adet; i++ {
		err := depo.Kaydet(uint64(i), metin, v)
		if err != nil {
			t.Fatal(err)
		}
	}

	sure := time.Since(baslangic)

	if depo.Sayi() != adet {
		t.Fatal("Kayit sayisi hatali")
	}

	hiz := float64(adet) / sure.Seconds()

	t.Logf("Kayit sayisi: %d", adet)
	t.Logf("Toplam sure: %v", sure)
	t.Logf("Saniyedeki Kaydet sayisi: %.2f", hiz)
}
