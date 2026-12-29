package koordinator

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestErenT1Plan(t *testing.T) {
	uyeler := []Uye{{ID: 4}, {ID: 2}, {ID: 1}, {ID: 5}, {ID: 3}}
	var adet [6]int
	for i := 1; i <= 10000; i++ {
		s := adaySirasi(uint64(i%1024), nil, uyeler)
		if s[0] == s[1] {
			t.Fatal("aynı düğüm")
		}
		adet[s[0]]++
		adet[s[1]]++
	}
	for _, n := range adet[1:] {
		if n < 3200 || n > 4800 {
			t.Fatal(adet)
		}
	}
	t.Log(adet[1:])
	if !reflect.DeepEqual(adaySirasi(0, []uint32{4, 8, 4}, uyeler), []uint32{4, 1, 2, 3, 5}) {
		t.Fatal("öncelik")
	}
}

func TestErenYedek(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	bekle := make(chan struct{})
	sonuc, e := onayTopla(ctx, []uint32{1, 2, 3}, 2, func(c context.Context, d uint32) bool {
		switch d {
		case 1:
			select {
			case <-bekle:
				return true
			case <-c.Done():
				return false
			}
		case 2:
			return false
		default:
			close(bekle)
			return true
		}
	})
	if e != nil || !reflect.DeepEqual(sonuc, []uint32{1, 3}) {
		t.Fatal(sonuc, e)
	}
	_, e = onayTopla(ctx, []uint32{1, 2}, 2, func(context.Context, uint32) bool { return false })
	if e != ErrYetersizKopya {
		t.Fatal(e)
	}
}
