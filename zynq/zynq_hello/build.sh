#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"

fw_source=${FW_SOURCE:-/srv/offline-fw/source}
fw_build=${FW_BUILD:-/srv/data/artifacts/petalinux/current/build}
image=${SDK_IMAGE:-offline/petalinux-sdk:2026.1}
for input in "$fw_source/include/fw/ipc_header.hpp" "$fw_build/libfw.a" "$fw_build/CMakeCache.txt"; do
    if [[ ! -r "$input" ]]; then
        echo "파일을 찾을 수 없습니다: $input (FW_SOURCE, FW_BUILD 경로를 확인하세요)" >&2
        exit 1
    fi
done

# ETL may live in the host checkout or at its original path in the SDK image.
etl_source=$(sed -n 's/^etl_SOURCE_DIR:[^=]*=//p' "$fw_build/CMakeCache.txt")
optional_mounts=()
for candidate in "${ETL_INCLUDE:-}" "$fw_source/third_party/etl/include" "${etl_source:+$etl_source/include}"; do
    if [[ -n "$candidate" && -r "$candidate/etl/string.h" ]]; then
        optional_mounts+=(-v "$(realpath "$candidate"):/fw-etl:ro")
        break
    fi
done

mkdir -p build
docker run --rm --pull=never --network none --user "$(id -u):$(id -g)" \
    -v "$PWD:/app:ro" -v "$PWD/build:/app/build:rw" \
    -v "$(realpath "$fw_source/include"):/fw-include:ro" \
    -v "$(realpath "$fw_build"):/fw-build:ro" "${optional_mounts[@]}" \
    --entrypoint /bin/bash "$image" -ec '
        source /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
        : "${CXX:?SDK CXX missing}" "${SDKTARGETSYSROOT:?SDK sysroot missing}"
        cmake -S /app -B /app/build -DCMAKE_TOOLCHAIN_FILE=/app/cmake/toolchain.cmake
        cmake --build /app/build --target app
    '

export LC_ALL=C
file build/app.elf
header=$(readelf -hW build/app.elf)
segments=$(readelf -lW build/app.elf)
dynamic=$(readelf -dW build/app.elf)
if [[ "$header" != *ELF64* || "$header" != *AArch64* || "$segments" == *INTERP* || "$dynamic" == *"(NEEDED)"* ]]; then
    echo "ELF 검증 실패: 정적 링크한 AArch64 ELF64 실행 파일이 필요합니다." >&2
    exit 1
fi
