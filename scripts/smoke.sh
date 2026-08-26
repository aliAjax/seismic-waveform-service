#!/usr/bin/env bash
set -euo pipefail
base=${BASE_URL:-http://127.0.0.1:8080}
curl -fsS "$base/healthz" >/dev/null
tmp=$(mktemp)
python3 - <<'PY' > "$tmp"
import struct
b=bytearray(48+600*2); b[8:13]=b'AAA  '; b[15:18]=b'BHZ'; b[18:20]=b'XX'; b[6:7]=b'D'; struct.pack_into('>HHBBB',b,20,2026,234,12,0,0); struct.pack_into('>HHHH',b,28,0,600,20,1); b[39]=3; struct.pack_into('>H',b,44,48)
for i in range(600): struct.pack_into('>h',b,48+i*2,(1000 if 200<i<300 else 2))
open('/dev/stdout','wb').write(b)
PY
resp=$(curl -fsS -X POST -H 'Content-Type: application/octet-stream' --data-binary @"$tmp" "$base/api/v1/waveforms/ingest"); echo "$resp" | grep -q 'segment'; curl -fsS "$base/api/v1/quality-reports"; curl -fsS "$base/api/v1/triggers"; curl -fsS -X POST "$base/api/v1/events/associate"; rm -f "$tmp"
echo 'smoke ok'
