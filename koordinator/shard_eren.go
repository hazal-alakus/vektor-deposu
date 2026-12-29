package koordinator

import (
	"context"
	"sort"
	"time"

	"vektordeposu/kumepb"
	"vektordeposu/vektor"
)

// Her yeni kayıt için canlı üyelerin tek bir anlık görüntüsünü kullan.
// 1024 mantıksal shard. Kalıcı atamalar önce, halkadaki yedekler sonra.
func adaySirasi(shard uint64, onceki []uint32, uyeler []Uye) []uint32 {
	canli := make(map[uint32]bool)
	var halka, sira []uint32
	for _, u := range uyeler {
		if u.ID != 0 && !canli[u.ID] {
			canli[u.ID] = true
			halka = append(halka, u.ID)
		}
	}
	sort.Slice(halka, func(i, j int) bool { return halka[i] < halka[j] })
	ekle := func(d uint32) {
		if canli[d] {
			sira = append(sira, d)
			delete(canli, d)
		}
	}
	for _, d := range onceki {
		ekle(d)
	}
	for i := range halka {
		ekle(halka[(int(shard)+i)%len(halka)])
	}
	return sira
}

// Bir hata alındığında diğer yazmaları beklemeden bir yedek başlat.
// Aynı anda en fazla R çağrı vardır. Her aday en çok bir kez denenir.
func onayTopla(ctx context.Context, aday []uint32, r int, yaz func(context.Context, uint32) bool) ([]uint32, error) {
	if r < 1 || len(aday) < r {
		return nil, ErrYetersizKopya
	}
	type yanit struct {
		i  int
		ok bool
	}
	ch := make(chan yanit, r)
	baslat := func(i int) {
		go func() {
			c, iptal := context.WithTimeout(ctx, 3*time.Second)
			defer iptal()
			ch <- yanit{i, yaz(c, aday[i])}
		}()
	}
	basarili := make([]bool, len(aday))
	sonraki, aktif := r, r
	for i := 0; i < r; i++ {
		baslat(i)
	}
	for aktif > 0 {
		a := <-ch
		aktif--
		if a.ok {
			basarili[a.i] = true
		} else if sonraki < len(aday) && ctx.Err() == nil {
			baslat(sonraki)
			sonraki++
			aktif++
		}
	}
	var sonuc []uint32
	for i, ok := range basarili {
		if ok {
			sonuc = append(sonuc, aday[i])
		}
	}
	if len(sonuc) != r {
		return nil, ErrYetersizKopya
	}
	return sonuc, nil
}

func (y *ShardYerlesim) erenYaz(ctx context.Context, id uint64, metin string, v []byte) ([]uint32, error) {
	shard := id % 1024
	onceki, _ := y.katalog.shardDugumleri(shard)
	aday := adaySirasi(shard, onceki, y.kume.CanliUyeler())
	onay, err := onayTopla(ctx, aday, y.kopya, func(c context.Context, d uint32) bool {
		istemci, e := y.kume.Istemci(d)
		if e != nil {
			return false
		}
		_, e = istemci.Kaydet(c, &kumepb.KaydetIstek{Id: id, Metin: metin, Vektor: v})
		return e == nil
	})
	if err != nil {
		return nil, err
	}
	if err = y.katalog.shardKaydet(shard, onay); err != nil {
		return nil, err
	}
	return onay, nil
}

func (y *ShardYerlesim) erenGetir(ctx context.Context, id uint64, dugumler []uint32) (string, error) {
	canli := map[uint32]bool{}
	for _, u := range y.kume.CanliUyeler() {
		canli[u.ID] = true
	}
	for _, ilk := range []bool{true, false} {
		for _, d := range dugumler {
			if canli[d] != ilk {
				continue
			}
			istemci, e := y.kume.Istemci(d)
			if e != nil {
				continue
			}
			c, iptal := context.WithTimeout(ctx, time.Second)
			g, e := istemci.Getir(c, &kumepb.GetirIstek{Id: id})
			iptal()
			if e == nil && g != nil && g.Bulundu {
				return g.Metin, nil
			}
		}
	}
	return "", ErrErisilemez
}

func (y *ShardYerlesim) erenSor(ctx context.Context, v []byte, k int) ([]vektor.Sonuc, int, int, error) {
	uyeler := y.kume.CanliUyeler()
	c, iptal := context.WithTimeout(ctx, 2*time.Second)
	defer iptal()
	type cevap struct {
		ok    bool
		liste []vektor.Sonuc
	}
	ch := make(chan cevap, len(uyeler))
	for _, u := range uyeler {
		go func(d uint32) {
			var a cevap
			defer func() { ch <- a }()
			istemci, e := y.kume.Istemci(d)
			if e != nil {
				return
			}
			// Yarım bir ADD ilk k içine girerse daha fazla aday iste.
			n := uint32(k)
			for n > 0 && c.Err() == nil {
				b, e := istemci.Ara(c, &kumepb.AraIstek{Vektor: v, K: n})
				if e != nil || b == nil {
					return
				}
				var liste []vektor.Sonuc
				for _, s := range b.Sonuclar {
					if y.katalog.varMi(s.Id) {
						liste = append(liste, vektor.Sonuc{ID: s.Id, Skor: s.Skor, Metin: s.Metin})
					}
				}
				a = cevap{true, liste}
				if len(liste) >= k || len(b.Sonuclar) < int(n) || n >= (1<<31) {
					return
				}
				n *= 2
			}
		}(u.ID)
	}
	tek := map[uint64]vektor.Sonuc{}
	sayi := 0
topla:
	for range uyeler {
		select {
		case <-c.Done():
			break topla
		case a := <-ch:
			if !a.ok {
				continue
			}
			sayi++
			for _, s := range a.liste {
				if eski, varMi := tek[s.ID]; !varMi || s.Skor > eski.Skor {
					tek[s.ID] = s
				}
			}
		}
	}
	liste := make([]vektor.Sonuc, 0, len(tek))
	for _, s := range tek {
		liste = append(liste, s)
	}
	sort.Slice(liste, func(i, j int) bool { return liste[i].ID < liste[j].ID })
	return vektor.EnIyiK(liste, k), sayi, len(uyeler), nil
}
