package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"

	"vektordeposu/vektor"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Kullanim: vektoruret <dosya> <adet>")
		os.Exit(1)
	}

	dosyaAdi := os.Args[1]

	adet, err := strconv.Atoi(os.Args[2])
	if err != nil || adet <= 0 {
		fmt.Println("Gecersiz vektor adedi")
		os.Exit(1)
	}

	if err := uret(dosyaAdi, adet); err != nil {
		fmt.Println("Hata:", err)
		os.Exit(1)
	}
}

func uret(dosyaAdi string, adet int) error {
	dosya, err := os.OpenFile(
		dosyaAdi,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return err
	}
	defer dosya.Close()

	yazici := bufio.NewWriterSize(dosya, 1024*1024)

	rng := rand.New(rand.NewSource(42))

	v := make([]float32, vektor.Boyut)
	kayit := make([]byte, 8+vektor.Bayt)

	for i := 0; i < adet; i++ {
		var toplam float64

		for j := range v {
			v[j] = rng.Float32()*2 - 1
			toplam += float64(v[j]) * float64(v[j])
		}

		norm := float32(math.Sqrt(toplam))

		for j := range v {
			v[j] /= norm
		}

		binary.LittleEndian.PutUint64(
			kayit[:8], uint64(i+1),
		)

		for j, x := range v {
			binary.LittleEndian.PutUint32(
				kayit[8+j*4:],
				math.Float32bits(x),
			)
		}

		if _, err := yazici.Write(kayit); err != nil {
			return err
		}
	}

	if err := yazici.Flush(); err != nil {
		return err
	}

	if err := dosya.Sync(); err != nil {
		return err
	}

	fmt.Printf("%d vektor olusturuldu.\n", adet)
	fmt.Printf("Dosya: %s\n", dosyaAdi)
	fmt.Printf("Boyut: %d bayt\n",
		int64(adet)*int64(8+vektor.Bayt))

	return nil
}
