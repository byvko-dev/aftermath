#!/bin/sh
# Timing matrix for the animated stat card prototype. Prints results only.
cd /app
set -a; . /app/proto.env; set +a
export LOG_LEVEL=error
ITERS=${ITERS:-30}

echo "== hardware"
grep -m1 "model name" /proc/cpuinfo
echo "nproc=$(nproc) cgroup_cpu_max=$(cat /sys/fs/cgroup/cpu.max 2>/dev/null)"
ls -l /dev/dri 2>&1 | tail -n +2
vainfo --display drm --device /dev/dri/renderD128 2>&1 | grep -E "Driver version|VAProfileAV1|VAProfileH264High|VAProfileHEVCMain " | head

run() {
	echo "== $*"
	animated-proto -iters "$ITERS" "$@" 2>&1 | grep -v '"level"'
}

echo "== today's still renderer (PNG), for reference"
baseline /tmp 2>&1 | grep -v '"level"'

echo "#### every design, session with 10 tanks (the heaviest case), intro"
run -design glass -tanks 10
run -design tower -tanks 10
run -design story -tanks 10 -seconds 5.6
run -design pixel -tanks 10
run -design pixel -tanks 10 -format gif
run -design hud -tanks 10
run -design ps2 -tanks 10

echo "#### career view and fewer tanks"
run -design glass -view career -tanks 10
run -design tower -view career -tanks 10
run -design glass -tanks 1
run -design glass -tanks 5

echo "#### seamless loops, 10 tanks"
run -design glass -tanks 10 -mode loop -seconds 3
run -design tower -tanks 10 -mode loop -seconds 3
run -design pixel -tanks 10 -mode loop -seconds 4
run -design hud -tanks 10 -mode loop -seconds 3
run -design ps2 -tanks 10 -mode loop -seconds 3

echo "#### width and resolution"
run -design glass -tanks 10 -width 640
run -design glass -tanks 10 -width 1300
run -design glass -tanks 10 -scale 1.5

echo "#### moving backdrop"
run -design glass -tanks 10 -mode loop -seconds 3 -backdrop -bgfps 10
run -design glass -tanks 10 -mode loop -seconds 3 -backdrop

echo "#### GPU video encode (VCN via VA-API) and software AV1"
run -design glass -tanks 10 -format avif-vaapi
run -design glass -tanks 10 -format avif-vaapi -mode loop -seconds 3 -backdrop -scale 1.5
run -design glass -tanks 10 -format mp4-vaapi -mode loop -seconds 3 -backdrop -scale 1.5
run -design glass -tanks 10 -format avif-svt -iters 10

echo "#### single core cost"
run -design glass -tanks 10 -workers 1 -iters 10
echo "== done"
