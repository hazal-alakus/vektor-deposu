package dugum

import (
	"encoding/binary"
	"math"
	"os"
	"syscall"

	"vektordeposu/vektor"
)

const aramaKayitBoyutu = 8 + vektor.Bayt

func vektorOku(kayit []byte) (uint64, []float32, error) {
	if len(kayit) != aramaKayitBoyutu {
		return 0, nil, vektor.ErrBoyut
	}

	id := binary.LittleEndian.Uint64(kayit[:8])

	v, err := vektor.Coz(kayit[8:])
	if err != nil {
		return 0, nil, err
	}

	return id, v, nil
}

func vektorleriAra(veri []byte, sorgu []float32, k int) ([]vektor.Sonuc, error) {
	if len(sorgu) != vektor.Boyut {
		return nil, vektor.ErrBoyut
	}

	if k <= 0 {
		return []vektor.Sonuc{}, nil
	}

	if len(veri)%aramaKayitBoyutu != 0 {
		return nil, vektor.ErrBoyut
	}

	adet := len(veri) / aramaKayitBoyutu

	if k > adet {
		k = adet
	}

	sonuclar := make([]vektor.Sonuc, 0, k)

	var v [vektor.Boyut]float32

	for i := 0; i < adet; i++ {
		baslangic := i * aramaKayitBoyutu
		bitis := baslangic + aramaKayitBoyutu

		kayit := veri[baslangic:bitis]

		id := binary.LittleEndian.Uint64(kayit[:8])

		for j := range v {
			ofset := 8 + j*4

			v[j] = math.Float32frombits(
				binary.LittleEndian.Uint32(kayit[ofset:]),
			)
		}

		skor := vektor.IcCarpim(sorgu, v[:])

		sonuc := vektor.Sonuc{
			ID:   id,
			Skor: skor,
		}

		if len(sonuclar) < k {
			sonuclar = append(sonuclar, sonuc)
			sonuclar = vektor.EnIyiK(sonuclar, k)
		} else {
			son := sonuclar[k-1]

			if skor > son.Skor ||
				(skor == son.Skor && id < son.ID) {

				sonuclar[k-1] = sonuc
				sonuclar = vektor.EnIyiK(sonuclar, k)
			}
		}
	}

	return sonuclar, nil
}

func vektorEsle(dosya *os.File) ([]byte, error) {
	bilgi, err := dosya.Stat()
	if err != nil {
		return nil, err
	}

	boyut := int(bilgi.Size())

	if boyut == 0 {
		return nil, nil
	}

	if boyut%aramaKayitBoyutu != 0 {
		return nil, vektor.ErrBoyut
	}

	veri, err := syscall.Mmap(
		int(dosya.Fd()),
		0,
		boyut,
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)

	if err != nil {
		return nil, err
	}

	return veri, nil
}

func vektorEslemeKaldir(veri []byte) error {
	if len(veri) == 0 {
		return nil
	}

	return syscall.Munmap(veri)
}

func vektorEslemeYenile(dosya *os.File, eski []byte) ([]byte, error) {
	yeni, err := vektorEsle(dosya)
	if err != nil {
		return eski, err
	}

	if err := vektorEslemeKaldir(eski); err != nil {
		_ = vektorEslemeKaldir(yeni)
		return eski, err
	}

	return yeni, nil
}
