#!/usr/bin/env bash
set -eo pipefail

if [[ ${1:-} != --inside ]]; then
    cd -- "$(dirname -- "$0")"
    sdk=${SDK_2021:-/opt/zynqmp-2021.1}
    fw=${FW_SOURCE:-..}
    if [[ -z ${FW_SOURCE:-} && -f ../fw/include/fw/ipc_header.hpp ]]; then fw=../fw; fi
    for item in "$sdk/environment-setup-cortexa72-cortexa53-xilinx-linux" \
                "$fw/CMakeLists.txt" "$fw/include/fw/ipc_header.hpp" \
                "$fw"/third_party/{etl,fmt,pugixml}/CMakeLists.txt; do
        [[ -r "$item" ]] || { echo "Missing: $item" >&2; exit 1; }
    done
    cache=${FW_BUILD:-/srv/data/artifacts/petalinux/current/build}/CMakeCache.txt
    settings=()
    if [[ -r "$cache" ]]; then
        settings=(-v "$(realpath "$cache"):/fw-settings.txt:ro")
        echo "FW options: $cache"
    elif [[ -n ${FW_BUILD:-} ]]; then
        echo "Missing: $cache" >&2
        exit 1
    else
        echo "No board cache. Using FW defaults on first configure (pool ~1 GiB)." >&2
    fi
    mkdir -p build-zynq
    exec docker run --rm --pull=never --network none --user "$(id -u):$(id -g)" \
        -v "$(realpath "$sdk"):/opt/zynqmp-2021.1:ro" \
        -v "$(realpath "$fw"):/fw-source:ro" -v "$PWD:/app:ro" \
        -v "$PWD/build-zynq:/out" "${settings[@]}" \
        --entrypoint /bin/bash offline/petalinux-sdk:2026.1 /app/build.sh --inside
fi

# Docker는 CMake 실행 환경으로만 사용한다. 컴파일러와 sysroot는 2021.1 SDK에서 가져온다.
export PATH=/usr/local/bin:/usr/bin:/bin
cmake_bin=$(command -v cmake)
unset LD_LIBRARY_PATH CC CXX CFLAGS CXXFLAGS CPPFLAGS LDFLAGS SDKTARGETSYSROOT
source /opt/zynqmp-2021.1/environment-setup-cortexa72-cortexa53-xilinx-linux
if [[ $($CXX -dumpmachine) != aarch64-xilinx-linux || $SDKTARGETSYSROOT != /opt/zynqmp-2021.1/sysroots/* ]]; then
    echo "Check SDK compiler/sysroot: $CXX ($SDKTARGETSYSROOT)" >&2
    exit 1
fi
export CFLAGS="$CFLAGS -march=armv8-a -mtune=cortex-a53"
export CXXFLAGS="$CXXFLAGS -march=armv8-a -mtune=cortex-a53"
options=()
if [[ -r /fw-settings.txt ]]; then
    while IFS= read -r option; do options+=("-D$option"); done < <(
        sed -nE '/^FW_[A-Z0-9_]+:(STRING=(0[xX][0-9a-fA-F]+|[0-9]+)|BOOL=(ON|OFF|TRUE|FALSE|0|1))$/p' /fw-settings.txt
    )
fi
if [[ ! -f /out/CMakeCache.txt ]] && command -v ninja >/dev/null; then options+=(-G Ninja); fi
"$cmake_bin" -S /app -B /out -DCMAKE_TOOLCHAIN_FILE=/app/toolchain.cmake \
    -DFW_SOURCE=/fw-source -DCMAKE_BUILD_TYPE=Release "${options[@]}"
"$cmake_bin" --build /out --target AFE_FCNT --parallel 2
export LC_ALL=C
elf=/out/AFE_FCNT.elf
reader=$(command -v aarch64-xilinx-linux-readelf || command -v readelf)
hdr=$("$reader" -hW "$elf")
seg=$("$reader" -lW "$elf")
if [[ $hdr != *ELF64* || $hdr != *AArch64* || $seg != *'/lib/ld-linux-aarch64.so.1'* ]]; then
    echo "Unexpected ELF architecture or interpreter" >&2
    exit 1
fi
echo "build-zynq/AFE_FCNT.elf: ELF64 AArch64"
"$reader" -dW "$elf" | grep NEEDED
"$reader" -VW "$elf" | grep -oE '(GLIBCXX|GLIBC|CXXABI)_[0-9.]+' | sort -Vu
