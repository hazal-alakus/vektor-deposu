package dugum

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"
	"vektordeposu/vektor"
)

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//
//  2. vektor.dat sonuna ekleyiniz → fsync
//
//  3. Ancak bundan sonra nil döndürünüz.
//
//     Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.
type DiskDepo struct {
	klasor      string
	mu          sync.RWMutex
	metinDosya  *os.File
	vektorDosya *os.File
	ofsetler    map[uint64]int64
	esleme      []byte
	bozuk       bool
}

// TODO: açık dosyalar, id → ofset haritası, mmap edilmiş bölge, kilitler...

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	if err := os.MkdirAll(klasor, 0755); err != nil {
		return nil, err
	}

	m, err := os.OpenFile(
		filepath.Join(klasor, "metin.dat"),
		os.O_CREATE|os.O_RDWR|os.O_APPEND,
		0644,
	)
	if err != nil {
		return nil, err
	}

	v, err := os.OpenFile(
		filepath.Join(klasor, "vektor.dat"),
		os.O_CREATE|os.O_RDWR|os.O_APPEND,
		0644,
	)
	if err != nil {
		m.Close()
		return nil, err
	}

	d := &DiskDepo{
		klasor:      klasor,
		metinDosya:  m,
		vektorDosya: v,
		ofsetler:    make(map[uint64]int64),
	}

	// 1. Metin kayitlarini kurtar.
	if err := d.metinKurtar(); err != nil {
		d.Kapat()
		return nil, err
	}

	// 2. Yarim vektor kayitlarini temizle.
	if err := d.vektorKurtar(); err != nil {
		d.Kapat()
		return nil, err
	}

	// 3. Iki dosyanin tutarliligini sagla.
	if err := d.tutarlilikSagla(); err != nil {
		d.Kapat()
		return nil, err
	}
	// 4. Vektor dosyasini bellege esle.
	d.esleme, err = vektorEsle(d.vektorDosya)
	if err != nil {
		d.Kapat()
		return nil, err
	}

	return d, nil
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.bozuk {
		return errors.New("depo kurtarma gerektiriyor")
	}

	if _, var_ := d.ofsetler[id]; var_ {
		return nil
	}

	if len(v) != 1536 {
		return errors.New("gecersiz vektor boyutu")
	}

	metinBayt := []byte(metin)

	if uint64(len(metinBayt)) > uint64(^uint32(0)) {
		return errors.New("metin cok uzun")
	}

	crc := crc32.ChecksumIEEE(metinBayt)

	baslik := make([]byte, 16)

	binary.LittleEndian.PutUint64(baslik[0:8], id)
	binary.LittleEndian.PutUint32(baslik[8:12], uint32(len(metinBayt)))
	binary.LittleEndian.PutUint32(baslik[12:16], crc)

	metinBilgi, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}

	vektorBilgi, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}

	metinOfset := metinBilgi.Size()
	vektorOfset := vektorBilgi.Size()

	// Hata durumunda dosyalari eski boyutlarina dondur.
	geriAl := func(yazmaHatasi error) error {
		e1 := d.metinDosya.Truncate(metinOfset)
		e2 := d.vektorDosya.Truncate(vektorOfset)
		e3 := d.metinDosya.Sync()
		e4 := d.vektorDosya.Sync()

		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			d.bozuk = true
			return errors.New("yazma ve geri alma basarisiz: " +
				yazmaHatasi.Error())
		}

		return yazmaHatasi
	}

	kayit := append(baslik, metinBayt...)

	if _, err := d.metinDosya.Write(kayit); err != nil {
		return geriAl(err)
	}

	if err := d.metinDosya.Sync(); err != nil {
		return geriAl(err)
	}

	vektorKayit := make([]byte, 1544)
	binary.LittleEndian.PutUint64(vektorKayit[0:8], id)
	copy(vektorKayit[8:], v)

	if _, err := d.vektorDosya.Write(vektorKayit); err != nil {
		return geriAl(err)
	}

	if err := d.vektorDosya.Sync(); err != nil {
		return geriAl(err)
	}
	// Vektor dosyasi buyudugu icin mmap eslemesini yenile.
	yeniEsleme, err := vektorEslemeYenile(
		d.vektorDosya,
		d.esleme,
	)
	if err != nil {
		return geriAl(err)
	}

	d.esleme = yeniEsleme
	d.ofsetler[id] = metinOfset

	return nil
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.getirKilitli(id)
}

func (d *DiskDepo) getirKilitli(id uint64) (string, bool, error) {
	if d.bozuk {
		return "", false, errors.New("depo kurtarma gerektiriyor")
	}

	ofset, ok := d.ofsetler[id]

	if !ok {
		return "", false, nil
	}

	baslik := make([]byte, 16)

	if _, err := d.metinDosya.ReadAt(baslik, ofset); err != nil {
		return "", false, err
	}

	kayitID := binary.LittleEndian.Uint64(baslik[0:8])
	uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
	crc := binary.LittleEndian.Uint32(baslik[12:16])

	if kayitID != id {
		return "", false, errors.New("ID uyusmazligi")
	}

	bilgi, err := d.metinDosya.Stat()
	if err != nil {
		return "", false, err
	}

	if int64(uzunluk) > bilgi.Size()-ofset-16 {
		return "", false, errors.New("eksik metin kaydi")
	}

	metinBayt := make([]byte, int(uzunluk))

	if _, err := d.metinDosya.ReadAt(metinBayt, ofset+16); err != nil {
		return "", false, err
	}

	if crc32.ChecksumIEEE(metinBayt) != crc {
		return "", false, errors.New("CRC32 uyusmazligi")
	}

	return string(metinBayt), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.bozuk {
		return nil, errors.New("depo kurtarma gerektiriyor")
	}

	sonuclar, err := vektorleriAra(d.esleme, sorgu, k)
	if err != nil {
		return nil, err
	}

	for i := range sonuclar {
		metin, bulundu, err := d.getirKilitli(sonuclar[i].ID)
		if err != nil {
			return nil, err
		}

		if !bulundu {
			return nil, errors.New("vektore ait metin bulunamadi")
		}

		sonuclar[i].Metin = metin
	}

	return sonuclar, nil
}
func (d *DiskDepo) Sayi() int {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return len(d.ofsetler)
}

func (d *DiskDepo) Kapat() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// mmap eslemesini kaldir.
	e0 := vektorEslemeKaldir(d.esleme)
	if e0 == nil {
		d.esleme = nil
	}

	// Dosyalari kapat.
	e1 := d.metinDosya.Close()
	e2 := d.vektorDosya.Close()

	d.bozuk = true

	if e0 != nil {
		return e0
	}

	if e1 != nil {
		return e1
	}

	return e2
}

func (d *DiskDepo) metinKurtar() error {
	bilgi, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}

	boyut := bilgi.Size()
	var ofset int64 = 0

	d.ofsetler = make(map[uint64]int64)

	for ofset < boyut {

		// Baslik eksikse taramayi durdur.
		if boyut-ofset < 16 {
			break
		}

		baslik := make([]byte, 16)

		if _, err := d.metinDosya.ReadAt(baslik, ofset); err != nil {
			return err
		}

		id := binary.LittleEndian.Uint64(baslik[0:8])
		uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
		crc := binary.LittleEndian.Uint32(baslik[12:16])

		// Metin eksikse taramayi durdur.
		if int64(uzunluk) > boyut-ofset-16 {
			break
		}

		metin := make([]byte, int(uzunluk))

		if _, err := d.metinDosya.ReadAt(metin, ofset+16); err != nil {
			return err
		}

		// CRC hataliysa taramayi durdur.
		if crc32.ChecksumIEEE(metin) != crc {
			break
		}

		// Saglam kaydin ofsetini sakla.
		d.ofsetler[id] = ofset

		// Sonraki kayda gec.
		ofset += 16 + int64(uzunluk)
	}

	// Bozuk veya yarim kalan bolumu temizle.
	if ofset < boyut {
		if err := d.metinDosya.Truncate(ofset); err != nil {
			return err
		}

		if err := d.metinDosya.Sync(); err != nil {
			return err
		}
	}

	return nil
}

func (d *DiskDepo) vektorKurtar() error {
	bilgi, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}

	boyut := bilgi.Size()

	const kayitBoyutu int64 = 1544

	saglamBoyut := boyut - (boyut % kayitBoyutu)

	// Sondaki yarim kaydi temizle.
	if saglamBoyut != boyut {
		if err := d.vektorDosya.Truncate(saglamBoyut); err != nil {
			return err
		}

		if err := d.vektorDosya.Sync(); err != nil {
			return err
		}
	}

	return nil
}

func (d *DiskDepo) tutarlilikSagla() error {
	metinBilgi, err := d.metinDosya.Stat()
	if err != nil {
		return err
	}

	vektorBilgi, err := d.vektorDosya.Stat()
	if err != nil {
		return err
	}

	var metinOfset int64
	var vektorOfset int64

	saglamOfsetler := make(map[uint64]int64)

	metinBaslik := make([]byte, 16)
	vektorBaslik := make([]byte, 8)

	for metinOfset < metinBilgi.Size() &&
		vektorOfset < vektorBilgi.Size() {

		if _, err := d.metinDosya.ReadAt(
			metinBaslik, metinOfset,
		); err != nil {
			return err
		}

		if _, err := d.vektorDosya.ReadAt(
			vektorBaslik, vektorOfset,
		); err != nil {
			return err
		}

		metinID := binary.LittleEndian.Uint64(
			metinBaslik[:8],
		)

		vektorID := binary.LittleEndian.Uint64(
			vektorBaslik,
		)

		if metinID != vektorID {
			break
		}

		uzunluk := binary.LittleEndian.Uint32(
			metinBaslik[8:12],
		)

		saglamOfsetler[metinID] = metinOfset

		metinOfset += 16 + int64(uzunluk)
		vektorOfset += 1544
	}

	if metinOfset != metinBilgi.Size() {
		if err := d.metinDosya.Truncate(metinOfset); err != nil {
			return err
		}

		if err := d.metinDosya.Sync(); err != nil {
			return err
		}
	}

	if vektorOfset != vektorBilgi.Size() {
		if err := d.vektorDosya.Truncate(vektorOfset); err != nil {
			return err
		}

		if err := d.vektorDosya.Sync(); err != nil {
			return err
		}
	}

	d.ofsetler = saglamOfsetler

	return nil
}
