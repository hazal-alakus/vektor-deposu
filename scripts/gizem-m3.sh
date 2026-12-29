#!/usr/bin/env bash
# Ölçüm için R=3, 3 düğüm: her ADD seçilen düğüme de gider.
# Kendi projesini kurar; ana kümenin verisini silmez.
set -euo pipefail
cd "$(dirname "$0")/.."
command -v python3 >/dev/null || { echo "Python 3 gerekli." >&2; exit 1; }
command -v docker >/dev/null || { echo "Docker gerekli." >&2; exit 1; }
kok=$PWD
cikti="$kok/m3-sonuclar-$(date +%Y%m%d-%H%M%S)-$$"
mkdir -p "$cikti"
ayar=$(mktemp --suffix=.json)
trap 'rm -f "$ayar"' EXIT
cat >"$ayar" <<'JSON'
{"services":{"koordinator":{"environment":{"YERLESIM":"shard","KOPYA":"3","EMBEDDER":"sahte-embedder","URETICI":""}}}}
JSON
export COMPOSE_FILE="$kok/docker-compose.yml:$ayar"
export COMPOSE_PROJECT_NAME="vektorm3-$(date +%s)-$$"
export DEPO=disk EMBEDDER=sahte-embedder DUGUM_SAYISI=3

temizle() {
    docker compose down -v --remove-orphans >&2 || echo "Test projesi temizlenemedi: $COMPOSE_PROJECT_NAME" >&2
    rm -f "$ayar"
}
trap temizle EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Hazır strace scripti .txt dosyasına yazıyor. Önceden var olan sonucu ezme.
if [[ -e strace-dugum-1.txt ]]; then
    echo "Önce mevcut strace-dugum-1.txt dosyasını başka bir klasöre taşıyın." >&2
    exit 1
fi

{
    uname -a
    command -v lscpu >/dev/null && lscpu || true
    command -v lsblk >/dev/null && lsblk -o NAME,ROTA,SIZE,TYPE || true
    docker info --format '{{.OperatingSystem}}'
    docker compose version
} > "$cikti/makine.txt"

stats() {
    timeout -k 2s 10s docker exec "$COMPOSE_PROJECT_NAME-koordinator-1" bash /kod/scripts/sor.sh STATS
}
bekle() {
    local hedef=$1
    local s
    for ((i=0; i<120; i++)); do
        s=$(stats 2>/dev/null || true)
        if awk -v hedef="$hedef" '
            /^DUGUM / && $4=="CANLI" && $5==hedef {canli++}
            /^TOPLAM / && $2==hedef {toplam=1}
            END {exit !(canli==3 && toplam==1)}
        ' <<< "$s"; then
            printf '%s\n' "$s"
            return 0
        fi
        sleep 1
    done
    echo "Beklenen 3 canlı düğüm ve $hedef kayıt doğrulanamadı." >&2
    return 1
}


izle() {
    local d="$COMPOSE_PROJECT_NAME-dugum-1"
    local k="$COMPOSE_PROJECT_NAME-koordinator-1"

    docker exec -d "$d" sh -c 'exec strace -q -c -f -o /tmp/strace.txt -p "$(pidof dugum)"'
    sleep 2
    docker exec "$d" pidof strace

    local sonuc=0
    timeout -k 5s 15m docker exec "$k" "$@" || sonuc=$?

    docker exec "$d" sh -c 'kill -INT "$(pidof strace)"'
    sleep 2
    docker exec "$d" cat /tmp/strace.txt | tee strace-dugum-1.txt

    return "$sonuc"
}

docker compose build koordinator dugum
for tekrar in 1 2 3; do
    docker compose up -d --no-deps --no-build koordinator dugum
    bekle 0 > "$cikti/stats-once-$tekrar.txt"

    izle yuk ekle -n 1000 -es 1 -ilk 1 |
        tee "$cikti/kaydet-$tekrar.log"
    mv strace-dugum-1.txt "$cikti/kaydet-$tekrar.txt"
    grep -Eq '^[[:space:]]*OK[[:space:]]+1000[[:space:]]*$' "$cikti/kaydet-$tekrar.log"
    bekle 1000 > "$cikti/stats-sonra-$tekrar.txt"

    izle yuk sor -n 100 -k 10 -es 1 |
        tee "$cikti/ara-$tekrar.log"
    mv strace-dugum-1.txt "$cikti/ara-$tekrar.txt"
    grep -Eq '^[[:space:]]*RESULTS cevap veren 3/3[[:space:]]+100[[:space:]]*$' "$cikti/ara-$tekrar.log"
    grep -Eq '[[:space:]]total[[:space:]]*$' "$cikti/kaydet-$tekrar.txt"
    grep -Eq '[[:space:]]total[[:space:]]*$' "$cikti/ara-$tekrar.txt"
    docker compose down -v --remove-orphans
done

# strace -c tablosunda calls sütunu 4. alandır; hata sütunu boş olabilir.
python3 - "$cikti" <<'PY'
from pathlib import Path
import sys

klasor = Path(sys.argv[1])
with (klasor / "ortalama.tsv").open("w") as f:
    print("Islem\tSistem_cagrisi\tTekrar1\tTekrar2\tTekrar3\tOrtalama", file=f)
    for islem in ("kaydet", "ara"):
        tekrarlar = []
        for i in range(1, 4):
            sayilar = {}
            for satir in (klasor / f"{islem}-{i}.txt").read_text().splitlines():
                alan = satir.split()
                if len(alan) not in (5, 6) or alan[-1] == "total":
                    continue
                try:
                    float(alan[0])
                    sayilar[alan[-1]] = int(alan[3])
                except ValueError:
                    continue
            if not sayilar:
                raise SystemExit(f"strace tablosu okunamadı: {islem}-{i}.txt")
            tekrarlar.append(sayilar)
        for cagri in sorted(set().union(*tekrarlar)):
            n = [r.get(cagri, 0) for r in tekrarlar]
            print(islem, cagri, *n, f"{sum(n)/3:.2f}", sep="\t", file=f)
PY
echo "M3 çıktıları: $cikti"
