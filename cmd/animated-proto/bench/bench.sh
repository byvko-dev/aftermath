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

run -format webp -mode intro -scale 1.0
run -format webp -mode intro -scale 1.25
run -format webp -mode intro -scale 1.5
run -format webp -mode intro -scale 1.0 -fps 24 -step 12
run -format webp -mode loop -scale 1.0 -seconds 3
run -format webp -mode loop -scale 1.0 -seconds 2 -fps 20
run -format webp -mode loop -scale 1.0 -seconds 3 -backdrop
run -format webp -mode loop -scale 1.0 -seconds 3 -backdrop -bgfps 10
run -format webp -mode loop -scale 0.8 -seconds 2 -fps 20 -backdrop
run -format gif -mode intro -scale 1.0
run -format avif-vaapi -mode intro -scale 1.0
run -format avif-vaapi -mode loop -scale 1.0 -seconds 3 -backdrop
run -format avif-vaapi -mode loop -scale 1.5 -seconds 3 -backdrop
run -format mp4-vaapi -mode loop -scale 1.5 -seconds 3 -backdrop
run -format avif-svt -mode intro -scale 1.0 -iters 10

echo "== single core cost"
run -format webp -mode intro -scale 1.0 -workers 1 -iters 10
echo "== done"
