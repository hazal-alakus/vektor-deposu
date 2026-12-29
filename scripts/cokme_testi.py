"""T2, T3 ve T4: ayrı Docker Compose kümelerinde gerçek istemci testleri."""
import argparse
import concurrent.futures
import json
import os
from pathlib import Path
import random
import socket
import subprocess
import tempfile
import threading
import time

ADRES = ("127.0.0.1", 7000)
DUGUM_SAYISI = 5
SORULAR = [f"Deneme kaydı {i * 173 + 1}" for i in range(20)]


class Istemci:
    def __enter__(self):
        self.soket = socket.create_connection(ADRES, timeout=30)
        self.soket.settimeout(200)
        self.dosya = self.soket.makefile("rwb")
        return self

    def __exit__(self, *args):
        self.dosya.close()
        self.soket.close()

    def satir(self):
        veri = self.dosya.readline()
        if not veri:
            raise ConnectionError("Koordinatör bağlantıyı kapattı.")
        return veri.decode("utf-8").rstrip("\r\n")

    def komut(self, komut):
        self.dosya.write((komut + "\n").encode("utf-8"))
        self.dosya.flush()
        return self.satir()

    def stats(self):
        uyeler = {}
        satir = self.komut("STATS")
        while satir.startswith("DUGUM "):
            _, no, _, durum, sayi = satir.split()
            uyeler[int(no)] = (durum, int(sayi))
            satir = self.satir()
        if not satir.startswith("TOPLAM "):
            raise RuntimeError("Beklenmeyen STATS cevabı: " + satir)
        return uyeler, int(satir.split()[1])

    def ask(self, soru, canli):
        ilk = self.komut("ASK 10 " + soru).split()
        if len(ilk) != 3 or ilk[0] != "RESULTS":
            raise RuntimeError("ASK başarısız: " + " ".join(ilk))
        n = int(ilk[1])
        if n != 10 or ilk[2] != f"{canli}/{canli}":
            raise RuntimeError("Eksik ASK sonucu: " + " ".join(ilk))
        return [self.satir() for _ in range(n)]


def metin(no):
    return f"Deneme kaydı {no}"


def bekle(aciklama, kontrol, saniye=90):
    son = time.monotonic() + saniye
    while time.monotonic() < son:
        try:
            sonuc = kontrol()
            if sonuc:
                return sonuc
        except (OSError, RuntimeError, ValueError):
            pass
        time.sleep(1)
    raise RuntimeError(aciklama + ": zaman aşımı")


class Kume:
    def __init__(self, ad, ayar):
        self.komut = [
            "docker", "compose", "-p", ad, "-f", "docker-compose.yml",
            "-f", str(ayar),
        ]
        self.env = dict(os.environ, DEPO="disk", EMBEDDER="sahte-embedder",
                        DUGUM_SAYISI=str(DUGUM_SAYISI))

    def calistir(self, *args):
        islem = subprocess.run(self.komut + list(args), env=self.env,
                               text=True, check=True, capture_output=True)
        return islem.stdout.strip()

    def baslat(self):
        self.calistir("up", "-d", "--no-deps", "--build", "koordinator", "dugum")
        self.canli_bekle(DUGUM_SAYISI, 120)

    def temizle(self):
        # Sadece bu test için üretilen benzersiz Compose projesini siler.
        self.calistir("down", "-v", "--remove-orphans")

    def canli_bekle(self, sayi, saniye=90):
        def kontrol():
            with Istemci() as c:
                uyeler, _ = c.stats()
                canli = [no for no, (durum, _) in uyeler.items() if durum == "CANLI"]
                return canli if len(canli) == sayi else None
        return bekle(f"{sayi} canlı düğüm", kontrol, saniye)

    def dugum_konteyneri(self, no):
        # Compose örnek numarası ile düğüm kimliği şablonda aynıdır.
        for cid in self.calistir("ps", "-aq", "dugum").splitlines():
            etiket = subprocess.check_output([
                "docker", "inspect", "-f",
                '{{index .Config.Labels "com.docker.compose.container-number"}}',
                cid], text=True).strip()
            if etiket == str(no):
                return cid
        raise RuntimeError(f"Düğüm {no} container'ı bulunamadı")

    def dugum_oldur(self, no):
        subprocess.run(["docker", "kill", "-s", "KILL", self.dugum_konteyneri(no)],
                       check=True, capture_output=True, text=True)

    def dugum_baslat(self, no):
        subprocess.run(["docker", "start", self.dugum_konteyneri(no)],
                       check=True, capture_output=True, text=True)

    def koordinator_oldur(self):
        self.calistir("kill", "-s", "KILL", "koordinator")

    def koordinator_baslat(self):
        self.calistir("start", "koordinator")
        self.canli_bekle(DUGUM_SAYISI)


def ekle(ilk, adet, hata_olabilir=False, ilerleme=None, baglanti_kesilebilir=False):
    """Yanıtı gerçekten OK olan id'leri tut; hiçbir kaydı varsayma."""
    onaylar = set()
    kilit = threading.Lock()

    def isci(baslangic):
        try:
            with Istemci() as c:
                for no in range(ilk + baslangic, ilk + adet, 8):
                    cevap = c.komut(f"ADD {no} {metin(no)}")
                    if cevap == "OK":
                        with kilit:
                            onaylar.add(no)
                            if ilerleme and len(onaylar) >= 16:
                                ilerleme.set()
                    elif not (hata_olabilir and cevap == "ERROR YETERSIZ_KOPYA"):
                        raise RuntimeError(f"ADD {no}: {cevap}")
        except OSError:
            # Yalnızca koordinatörün yük altında öldürüldüğü deneyde
            # bağlantının kesilmesi beklenir. OK alınmayan id'yi sayma.
            if not baglanti_kesilebilir:
                raise

    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as havuz:
        list(havuz.map(isci, range(8)))
    return sorted(onaylar)


def getir_dogrula(ids):
    with Istemci() as c:
        for no in ids:
            cevap = c.komut(f"GET {no}")
            if cevap != "TEXT " + metin(no):
                raise RuntimeError(f"GET {no}: {cevap!r}, doğru metin dönmedi")


def sorulari_sor(canli):
    with Istemci() as c:
        return [c.ask(soru, canli) for soru in SORULAR]


def t2(kume):
    ids = ekle(1, 10000)
    if len(ids) != 10000:
        raise RuntimeError("T1 ön koşulu: 10.000 OK alınmadı")

    def dengeli():
        with Istemci() as c:
            uyeler, toplam = c.stats()
        sayilar = [sayi for durum, sayi in uyeler.values() if durum == "CANLI"]
        # R=2 ve 5 düğüm -> ortalama 4000, kabul aralığı 3200..4800.
        return (toplam == 10000 and len(sayilar) == 5 and sum(sayilar) == 20000
                and all(3200 <= s <= 4800 for s in sayilar))

    bekle("T1 dağılımı (3200–4800)", dengeli)
    with Istemci() as c:
        uyeler, toplam = c.stats()
        print("T1 STATS:", uyeler, flush=True)
        print("T1 toplam kayıt:", toplam, flush=True)
    getir_dogrula(ids)
    once = sorulari_sor(5)
    kume.dugum_oldur(3)
    kume.canli_bekle(4)
    getir_dogrula(ids)
    sonra = sorulari_sor(4)
    if once != sonra:
        raise RuntimeError("20 ASK sorgusunun sonuçları çökmeden öncekiyle aynı değil")
    print("T2: 10.000 GET ve 20 ASK doğrulandı.", flush=True)


def t3(kume):
    # Veri içeren bir düğümü, ADD yükü devam ederken öldür.
    ilerleme = threading.Event()
    no = random.Random(3).randint(1, 5)
    with concurrent.futures.ThreadPoolExecutor(max_workers=1) as havuz:
        islem = havuz.submit(ekle, 1, 10000, True, ilerleme)
        if not ilerleme.wait(120) or islem.done():
            raise RuntimeError("ADD yükü sırasında çökme oluşturulamadı")
        print(f"T3: yük devam ederken düğüm {no} öldürülüyor.", flush=True)
        kume.dugum_oldur(no)
        if islem.done():
            raise RuntimeError("Çökme anında yükün sürdüğü doğrulanamadı")
        kume.canli_bekle(4)
        kume.dugum_baslat(no)
        kume.canli_bekle(5)
        ids = islem.result()

    if not ids:
        raise RuntimeError("T3 için hiç OK alınmadı")
    getir_dogrula(ids)
    with Istemci() as c:
        uyeler, toplam = c.stats()
        if toplam != len(ids) or uyeler.get(no, ("OLU", 0))[0] != "CANLI":
            raise RuntimeError("Katalog sayısı veya yeniden açılan düğüm tutarsız")
    # Düğümün açılıp kayıt sayısını kalp atışıyla bildirdiğini de doğrula.
    def kurtarildi():
        with Istemci() as c:
            uyeler, _ = c.stats()
            durum, sayi = uyeler.get(no, ("OLU", 0))
            return durum == "CANLI" and sayi > 0

    bekle("Yeniden açılan düğümün kayıt bildirimi", kurtarildi)
    print(f"T3: {len(ids)} OK kaydı doğrulandı.", flush=True)


def t4(kume):
    ids = ekle(1, 5000)
    if len(ids) != 5000:
        raise RuntimeError("T4: 5.000 OK alınmadı")
    kume.koordinator_oldur()
    kume.koordinator_baslat()
    getir_dogrula(ids)
    with Istemci() as c:
        _, toplam = c.stats()
        if toplam != 5000:
            raise RuntimeError(f"Kurtarılan katalog sayısı {toplam}, beklenen 5000")
        if c.komut("ADD 1 " + metin(1)) != "ERROR VAR":
            raise RuntimeError("Tekrarlanan ADD reddedilmedi")
        if c.komut("ADD 5001 " + metin(5001)) != "OK":
            raise RuntimeError("Yeniden başlatmadan sonra ADD başarısız")
    getir_dogrula([5001])
    print("T4: 5.000 eski kayıt ve 1 yeni kayıt doğrulandı.", flush=True)

    # B2 bölümündeki ek koşul: koordinatörü yük altında da öldür.
    ilerleme = threading.Event()
    with concurrent.futures.ThreadPoolExecutor(max_workers=1) as havuz:
        islem = havuz.submit(ekle, 5002, 5000, False, ilerleme, True)
        if not ilerleme.wait(120) or islem.done():
            raise RuntimeError("Koordinatör çökmesi sırasında ADD yükü oluşturulamadı")
        kume.koordinator_oldur()
        yeni_onaylar = islem.result()
    if len(yeni_onaylar) == 5000:
        raise RuntimeError("Yük, koordinatör öldürülmeden bitmiş olabilir")
    kume.koordinator_baslat()
    getir_dogrula(ids + [5001] + yeni_onaylar)
    with Istemci() as c:
        _, toplam = c.stats()
        # Çökme anında fsync'i bitip henüz OK gönderilmemiş kayıtlar
        # olabilir, bu yüzden sayının tam eşit olması şart değildir.
        if toplam < 5001 + len(yeni_onaylar):
            raise RuntimeError("Onay alınmış bir katalog kaydı kayboldu")
        if c.komut("ADD 10002 " + metin(10002)) != "OK":
            raise RuntimeError("Yük altında çökmeden sonra yeni ADD başarısız")
    getir_dogrula([10002])
    print(f"B2: yük altında çökmeden önce alınan {len(yeni_onaylar)} ek OK doğrulandı.",
          flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("testler", nargs="*", type=str.upper,
                        help="T2 T3 T4; boş bırakılırsa üçü de")
    args = parser.parse_args()
    testler = {"T2": t2, "T3": t3, "T4": t4}
    secilen = args.testler or list(testler)
    if any(ad not in testler for ad in secilen):
        parser.error("Geçersiz test adı. T2, T3, T4 kullanın.")
    hata = False

    # kume.conf ve .env'yi değiştirmeden yalnız test ortamında gerçek disk,
    # shard, R=2 ve sahte embedder kullanılır. 7000/7001 boş olmalıdır.
    with tempfile.TemporaryDirectory(prefix="vektor-test-") as tmp:
        ayar = Path(tmp) / "ayar.json"
        ayar.write_text(json.dumps({"services": {"koordinator": {"environment": {
            "YERLESIM": "shard", "KOPYA": "2", "EMBEDDER": "sahte-embedder",
            "URETICI": ""}}}}))
        for ad in secilen:
            proje = f"vektortest-{os.getpid()}-{time.time_ns()}-{ad.lower()}"
            kume = Kume(proje, ayar)
            print(f"{ad} başlıyor ({proje})", flush=True)
            try:
                kume.baslat()
                testler[ad](kume)
            except (Exception, KeyboardInterrupt) as exc:
                hata = True
                ayrinti = getattr(exc, "stderr", "") or str(exc)
                print(f"{ad}: KALDI ({ayrinti.strip()})", flush=True)
                if isinstance(exc, KeyboardInterrupt):
                    break
            else:
                print(f"{ad}: GECTI", flush=True)
            finally:
                try:
                    kume.temizle()
                except (OSError, subprocess.CalledProcessError) as exc:
                    hata = True
                    print(f"Test ortamı temizlenemedi: {proje}: {exc}", flush=True)
    return int(hata)


if __name__ == "__main__":
    raise SystemExit(main())
