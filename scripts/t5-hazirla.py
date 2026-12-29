import sys
import struct
import zlib
import os
from pathlib import Path

kaynak = Path(sys.argv[1])
hedef = Path(sys.argv[2])

KAYIT_BOYUTU = 1544
ADET = 1000000

if kaynak.stat().st_size != ADET * KAYIT_BOYUTU:
    raise ValueError("Kaynak dosya bir milyon vektor icermiyor")

hedef.mkdir(parents=True, exist_ok=False)

with kaynak.open("rb") as kaynak_dosya, \
     (hedef / "vektor.dat").open("xb") as vektor_dosya, \
     (hedef / "metin.dat").open("xb") as metin_dosya:

    for i in range(ADET):
        kayit = kaynak_dosya.read(KAYIT_BOYUTU)

        if len(kayit) != KAYIT_BOYUTU:
            raise ValueError("Eksik vektor kaydi")

        kimlik = struct.unpack("<Q", kayit[:8])[0]

        metin = f"T5 kaydi {kimlik}".encode("utf-8")
        crc = zlib.crc32(metin) & 0xffffffff

        baslik = struct.pack("<QII", kimlik, len(metin), crc)

        vektor_dosya.write(kayit)
        metin_dosya.write(baslik + metin)

        if (i + 1) % 100000 == 0:
            print(f"{i + 1} kayit hazirlandi")

    for dosya in (vektor_dosya, metin_dosya):
        dosya.flush()
        os.fsync(dosya.fileno())

print("T5 veri deposu hazir.")