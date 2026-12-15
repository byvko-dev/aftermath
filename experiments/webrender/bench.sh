#!/bin/sh
# One-shot benchmark for a GPU node: host facts, GPU probes, then timings, most
# important first so a Job deadline only cuts the tail. Finishes in ~12 min.
# Usage: bench.sh [quick]   (quick = tiny runs for a smoke test)
set -u
cd /app
set -a; . ./proto.env; set +a
N=20; CONC=1,2,4,8; BD=8; T=120
if [ "${1:-}" = quick ]; then N=2; CONC=2; BD=1; T=300; fi
B="/app/webrender -flags no-sandbox,disable-dev-shm-usage"
echo "== host"; date -u; uname -m; nproc; grep -E "MemTotal|model name" /proc/meminfo /proc/cpuinfo | sort -u | head -3
cat /sys/fs/cgroup/cpu.max 2>/dev/null; ls -l /dev/dri 2>&1
vulkaninfo --summary 2>&1 | grep -E "deviceName|driverName|driverInfo" | head -6
for g in vulkan gl-egl; do
  echo "== probe $g"; timeout 40 $B -probe -gpu $g 2>&1 | grep -E '"webgl2"|"webgpu"|error' | head -4
done
# Use the backend whose WebGL reaches the real GPU.
G=vulkan
if ! timeout 40 $B -probe -gpu vulkan 2>&1 | grep '"webgl2"' | grep -qiE "amd|radeon|radv"; then G=gl-egl; fi
echo "== chosen backend: $G"

echo "== bench $G, 13 designs, 10-tank session payload, 1200 px wide, 1 browser, 1 tab per design"
timeout $T $B -gpu $G -n $N -conc "" -format jpeg 2>&1 | grep -v "^{"
echo "== throughput $G, 1 browser, 2 tabs per design"
timeout $T $B -gpu $G -tabs 2 -n 1 -conc $CONC -format jpeg 2>&1 | grep -v "^{\|^first"
echo "== images ($G)"
timeout 90 $B -gpu $G -n 1 -conc "" -emit -format jpeg 2>&1 | sed -n '/BEGIN-IMAGE/,/END-IMAGE/p'
echo "== formats on $G (interleaved: frame only, jpeg, png, webp)"
timeout $T $B -gpu $G -designs timing,glass,shader,ps2,kinetic -breakdown -n $BD 2>&1 | grep -v "^{"
echo "== high-res: 2400 px wide on $G"
timeout $T $B -gpu $G -designs timing,bento,pixel,bf,ps2,glass,shader -width 2400 -n 10 -conc "" -format jpeg 2>&1 | grep -v "^{\|^first"
echo "== fluid layout at 640 px on $G"
timeout 60 $B -gpu $G -designs timing,bento,ticker,pipboy,bf -layout 640 -width 640 -n 8 -conc "" -format jpeg 2>&1 | grep -v "^{\|^first"
echo "== throughput $G, 2 browsers, 1 tab per design"
timeout $T $B -gpu $G -browsers 2 -n 1 -conc $CONC -format jpeg 2>&1 | grep -v "^{\|^first"
echo "== CPU only (swiftshader), for comparison"
timeout $T $B -gpu swiftshader -designs timing,bento,pixel,bf,ps2,glass,shader -n 8 -conc "" -format jpeg 2>&1 | grep -v "^{\|^first"
echo "== done"; date -u
