# 다음 작업자를 위한 인수인계

최신 조작 가능한 프로토타입의 개발 내용은 [prototype/HANDOFF.md](prototype/HANDOFF.md)를 확인하세요.
아래는 루트 폴더의 기존 GUI 시안에 대한 기록입니다.

이 문서는 기존 대화의 작업 요약이며 대화 원문은 아닙니다. 코드와 GUI 이미지의 현재 상태를 함께 전달합니다.

## 다음 작업 시작 방법
먼저 이 문서와 소스를 읽고 현재 구현 상태를 확인하세요. 사용자는 GUI 검토 단계입니다. 명시적인 추가 요청 없이 실제 통신이나 시나리오 실행을 구현하지 마세요. 한국어로 소통하고 기존 화면을 이어서 수정하세요. 현재 코드와 이 문서를 함께 참고하세요.

## 목적과 요구사항
Windows PC에서 실행할 확장 가능한 장비 모의 소프트웨어입니다.
- 복수 TCP/UDP 클라이언트, TCP 서버 통신.
- Excel ICD 가져오기, ICD 선택 및 필드 편집 후 메시지 송신.
- ICD 헤더 예: SRC 0xAAAA, DST 0xBBBB, CMD 0xCCCC. 필드 길이, 엔디언, 패킷 구조는 미정.
- ICD 수신으로 BIT 상태와 스펙트럼 표시, 데이터 저장. 실제 수신 형식은 사용자가 프로토타입 진행 중 제공 예정.
- 연결별 Local IP/Port와 Remote IP/Port를 명확히 표시. 서버 Listen 소켓과 Accepted 소켓 구분.
- 소켓 현황과 ICD 메시지는 같은 화면: 왼쪽 소켓 선택 → 연결 → ICD 선택 → 송신. 이미 연결된 소켓은 연결 단계를 생략.
- 가장 중요한 후속 기능은 Scratch 형태의 블록형 시나리오 편집과 자동 시험. ICD를 가져오면 메시지 블록 생성. 각 활동 또는 활동 묶음 반복 지원. 추후 신호 발생기 제어와 추가 요구사항 예정.

## 현재 구현 범위
Python + PySide6로 GUI 프로토타입만 구현했습니다. 소켓 연결/해제, 송신은 메모리상의 예시 상태 전환이며 실제 네트워크 작업을 하지 않습니다. Excel 파싱, 실수신, 저장, 실제 FFT, 장비 제어, 시나리오 실행은 미구현입니다.
- ICD 송수신: 소켓 목록, 연결 상태, ICD 목록, SRC/DST/CMD 및 예시 페이로드 편집, 송신 미리보기, 로그.
- 소켓 상세: Local/Remote, Listen/Accepted 구분, 필터, 송신 대상으로 선택.
- ICD 정의와 정적 스펙트럼 화면.
- 연결 추가 대화상자와 예시 서버 클라이언트 접속.
- 시나리오: 왼쪽 블록 팔레트, 가운데 반복 블록, 오른쪽 소켓/ICD 필드 속성. 주파수 설정 → 500ms 대기 → 상태 조회를 10회 반복하는 정적 시안.
- 시나리오 블록은 QPainter로 그린 화면입니다. 드래그/조립, 자동 블록 생성, 실행은 구현하지 않았습니다. 시나리오 속성은 실제 연결 상태와 별개인 고정 예시입니다.
- 송신 대상 변경 시 ICD 선택을 초기화합니다. 서버 Listen 소켓으로 송신할 수 없으며 Accepted 소켓을 선택합니다. ICD DST는 네트워크 소켓을 변경하지 않습니다.

## 개발 방향 및 성능 논의
현재 설치 의존성은 PySide6-Essentials 6.8.3뿐입니다. 향후 NumPy/PyQtGraph, openpyxl, PyVISA 등을 검토했습니다. Blockly를 QtWebEngine/QWebChannel로 임베딩하고 Python 실행 엔진을 분리하는 방향을 추천했지만 아직 도입하지 않았습니다. QtWebEngine에는 추가 의존성이 필요합니다.
64KB 메시지 초당 250개는 약 16MB/s, 시간당 57.6GB입니다(64KiB라면 약 16.384MB/s). 스택의 성능은 수신/파싱/저장/화면 갱신 분리, 바이너리 일괄 저장, 제한된 큐, 화면 갱신 20~30fps 등 실제 설계와 Windows 부하 시험에 달려 있습니다. 성능 보장 또는 벤치마크 결과는 없습니다. UDP IPv4 단일 데이터그램 최대 페이로드 65507바이트이므로 64KiB는 하나에 담을 수 없습니다. 실제 메시지 형식, FFT 조건, 연결별/총 데이터율은 미정입니다.

## 파일 안내
- src/ds_simulator/app.py: 창, 페이지 이동, 소켓 상세, ICD 정의, 스펙트럼, 연결 설정, 실행 CLI.
- workspace.py: 통합 소켓/ICD 송수신 화면과 예시 상태 관리.
- preview_data.py: 연결/소켓/ICD 샘플 데이터.
- scenario_preview.py: 정적 블록 시나리오 화면.
- widgets.py, theme.py: 공통 위젯, 정적 그래프, 스타일.
- docs/ui-scenario.png: 최신 시나리오 시안.
- docs/ui-workspace.png: 통합 송수신 화면의 송신 준비 상태.
- docs/ui-before-connect.png: 연결 전 상태.
- 나머지 이미지 일부는 이전 단계 캡처이며 최신 내비게이션과 차이가 있을 수 있습니다.

## 실행
Windows Python 3.12 권장:
```powershell
py -3.12 -m venv .venv
.\.venv\Scripts\python.exe -m pip install -e .
.\.venv\Scripts\python.exe -m ds_simulator.app
```
uv 사용 시 `uv sync --locked`, `uv run ds-simulator`.
Linux 무화면 캡처 예:
```sh
QT_QPA_PLATFORM=offscreen .venv/bin/python -m ds_simulator.app --page scenario --screenshot docs/ui-scenario.png
```
페이지: workspace, sockets, icd, spectrum, scenario.
송수신 예시 상태: --preview-stage initial / connected / ready.

## 검증 및 전달 상태
Linux Qt offscreen으로 화면 캡처 및 예시 연결/해제, 대상 변경, ICD 선택, HEX 유효성, 필터, 서버 Accepted 선택 흐름을 확인했습니다. 영구 테스트 파일은 없으며 Windows 실기 검증은 하지 않았습니다. PySide6 6.12에서 종료 불안정이 관찰되어 6.8.3으로 고정했습니다.
원본 저장소: ekdls278/DS_GUI_SIMULATOR, main. GUI 소스, 화면 이미지, 이 인수인계 문서를 함께 버전 관리합니다. 새 작업자는 이 문서가 포함된 최신 커밋을 가져와 시작하세요. ZIP에는 .git, .venv, 캐시, 비밀 설정을 포함하지 않습니다.

## 마지막 진행 상황
사용자가 개발 전에 시나리오 GUI만 요청했고 docs/ui-scenario.png를 제공했습니다. 그 다음 공유 링크가 스크롤 중 흰 화면이 되는 문제 때문에 다른 계정으로 작업을 이어갈 방법을 요청하여 이 인수인계 패키지를 만들었습니다. 다음 단계는 사용자의 GUI 피드백 또는 후속 요구사항을 받아 진행하는 것입니다.













===========

docker run --rm --pull=never --network none --entrypoint /bin/bash offline/petalinux-sdk:2026.1 -ec '
source /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
echo "SDK 경로: $SDKTARGETSYSROOT"
echo "컴파일러가 사용하는 경로:"
$CXX $CXXFLAGS -print-sysroot
echo "컴파일러가 찾은 파일:"
for lib in libstdc++.a libm.a libc.a; do
    $CXX $CXXFLAGS -print-file-name="$lib"
done
echo "SDK 안에 실제로 있는 파일:"
find -H "$SDKTARGETSYSROOT" \( -name libstdc++.a -o -name libm.a -o -name libc.a \) -print
'
SDK 경로: /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
컴파일러가 사용하는 경로:
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
컴파일러가 찾은 파일:
libstdc++.a
libm.a
libc.a
SDK 안에 실제로 있는 파일:
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/root’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/var/lib/nfs/statd/sm’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/var/lib/nfs/statd/sm.bak’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/var/lib/sudo’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/etc/credstore’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/etc/sudoers.d’: Permission denied
find: ‘/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/etc/credstore.encrypted’: Permission denied




===
docker run --rm --pull=never --network none --entrypoint /bin/sh offline/petalinux-sdk:2026.1 -c 'find /opt/amd-sdk -name "environment-setup-*" -o -name "ld-musl-aarch64.so.1" -o -name "libc.a" -o -name "libm.a" -o -name "libstdc++.a" 2>/dev/null'



====

#!/usr/bin/env bash
# Run on the VMware Linux host with Bash. Requires no package installation.
export LC_ALL=C

elf_info() {
    local elf=$1 reader=$2
    command -v file >/dev/null && file -L "$elf"
    "$reader" -hW "$elf" | grep -E 'Class:|Machine:|Type:'
    "$reader" -lW "$elf" | grep -E 'INTERP|Requesting program interpreter'
    "$reader" -dW "$elf" | grep '(NEEDED)'
    "$reader" -nW "$elf" | grep -E 'OS: Linux|ABI:'
    "$reader" -VW "$elf" | grep -oE '(GLIBCXX|GLIBC|CXXABI)_[0-9.]+' | sort -Vu | xargs -r echo 'Required symbol versions:'
    return 0
}

# Each environment is tested in its own shell and uses only its own flags.
probe_compiler() (
    local label=$1 kind=$2 target reader archive path mode elf header segments dynamic var
    local -a compiler cxxflags ldflags
    if [[ $kind == setup ]]; then
        if ! source "$label"; then
            echo "RESULT SETUP_FAILED | $label"
            return
        fi
    else
        CXX=$label
        unset CXXFLAGS LDFLAGS SDKTARGETSYSROOT
    fi
    read -ra compiler <<< "${CXX:-}"
    [[ $kind == direct ]] && compiler=("$label")
    if [[ -n ${3:-} ]]; then
        compiler+=("--sysroot=$3")
        label="$label --sysroot=$3"
    fi
    read -ra cxxflags <<< "${CXXFLAGS:-}"
    read -ra ldflags <<< "${LDFLAGS:-}"
    if (( ${#compiler[@]} == 0 )); then echo "RESULT MISSING_CXX | $label"; return; fi
    if ! target=$("${compiler[@]}" -dumpmachine); then echo "RESULT DRIVER_FAILED | $label"; return; fi
    printf '\nToolchain: %s -> %s\n' "$label" "$target"
    case "$target" in aarch64*-linux*) ;; *) echo 'Skipped: target is outside AArch64 Linux'; return ;; esac

    if [[ $kind == setup ]]; then
        for var in CC CXX SDKTARGETSYSROOT CFLAGS CXXFLAGS LDFLAGS PATH; do
            printf '  %s=%s\n' "$var" "${!var}"
        done
    fi
    "${compiler[@]}" --version | head -n 1
    printf '  compiler sysroot: '; "${compiler[@]}" "${cxxflags[@]}" -print-sysroot
    for archive in libstdc++.a libm.a libc.a libgcc_eh.a crt1.o; do
        path=$("${compiler[@]}" "${cxxflags[@]}" -print-file-name="$archive")
        if [[ $path != "$archive" && -f $path ]]; then
            printf '  %s -> %s\n' "$archive" "$path"
        else
            printf '  %s -> unresolved (%s)\n' "$archive" "$path"
        fi
    done
    reader=$(command -v readelf || command -v "${target}-readelf")
    if [[ -z $reader ]]; then reader=$("${compiler[@]}" -print-prog-name=readelf); fi
    for mode in static dynamic; do
        local -a link=()
        [[ $mode == static ]] && link=(-static)
        elf="$probe_tmp/$mode.elf"
        if ! "${compiler[@]}" "${cxxflags[@]}" -std=c++17 -mcpu=cortex-a53 \
             "$probe_tmp/probe.cpp" "${ldflags[@]}" "${link[@]}" -pthread -lm -o "$elf" \
             >"$probe_tmp/link.log" 2>&1; then
            echo "RESULT ${mode^^}_LINK_FAILED | $label"
            sed -n '1,25p' "$probe_tmp/link.log"
            continue
        fi
        if ! header=$("$reader" -hW "$elf") || ! segments=$("$reader" -lW "$elf") || ! dynamic=$("$reader" -dW "$elf"); then
            echo "RESULT ${mode^^}_ELF_UNVERIFIED | $label"
            continue
        fi
        elf_info "$elf" "$reader"
        if [[ $header != *ELF64* || $header != *AArch64* ]]; then
            echo "RESULT ${mode^^}_WRONG_ARCH | $label"
        elif [[ $mode == static && ( $segments == *INTERP* || $dynamic == *'(NEEDED)'* ) ]]; then
            echo "RESULT STATIC_HAS_DYNAMIC_DEPS | $label"
        else
            echo "RESULT ${mode^^}_OK | $label"
        fi
    done
)

offline_names=(
    -iname '*glibc*staticdev*' -o -iname '*libc6*staticdev*' -o -iname '*libstdc++*staticdev*' -o -iname '*musl*staticdev*'
    -o -iname 'libc6-dev*arm64*.deb' -o -iname 'libstdc++*dev*arm64*.deb'
    -o -iname '*2021.1*.sh' -o -iname '*2021.1*.run' -o -iname 'sdk.sh'
)
image_probe() (
    probe_tmp=$(mktemp -d) || exit 1
    trap 'rm -rf -- "$probe_tmp"' EXIT
    cat > "$probe_tmp/probe.cpp" <<'CPP'
#include <iostream>
#include <thread>
int main() {
    std::thread worker([] { std::cout << "Zynq SDK probe\n"; });
    worker.join();
}
CPP
    command -v cmake >/dev/null && cmake --version | head -n 1
    roots=()
    for dir in /opt /usr /srv /sdk /tools /workspace /work /build /home; do [[ -d $dir ]] && roots+=("$dir"); done
    find "${roots[@]}" -name .git -prune -o \( -type f -o -type l \) \( \
        -name 'environment-setup-*' -o -name 'aarch64*linux*g++' -o -name 'libc.a' \
        -o -name 'libm.a' -o -name 'libstdc++.a' -o -name 'ld-musl-aarch64.so.1' \
        -o -name 'ld-linux-aarch64.so.1' -o -name 'libstdc++.so.6' -o "${offline_names[@]}" \) -print \
        >"$probe_tmp/inventory" 2>"$probe_tmp/find-errors"
    if [[ -s $probe_tmp/find-errors ]]; then echo 'Some directories were unreadable.'; fi
    echo 'SDK files and package candidates (paths can also refer to host libraries):'
    sort -u "$probe_tmp/inventory"
    # Source installed SDK setups only. Ignore Yocto build intermediates and templates.
    while IFS= read -r setup; do
        [[ -d $(dirname -- "$setup")/sysroots ]] || continue
        probe_compiler "$setup" setup
    done < <(awk -F/ '$NF ~ /^environment-setup-/' "$probe_tmp/inventory" | sort -u)
    # A standalone driver gets only its own default sysroot, including musl drivers.
    while IFS= read -r driver; do
        [[ -x $driver ]] || continue
        probe_compiler "$driver" direct
        # Yocto SDKs can also ship a musl compiler without a separate setup script.
        # Only try distinctly named musl target roots inside that same SDK.
        if [[ $driver == */sysroots/* && $driver == *-musl-g++ && $("$driver" -dumpmachine 2>/dev/null) == aarch64*-linux-musl* ]]; then
            for root in "${driver%%/sysroots/*}"/sysroots/*-linux-musl*; do
                case "${root##*/}" in aarch64*|cortexa53*|cortexa72*|armv8a*) ;; *) continue ;; esac
                [[ -e $root/usr/include/features.h && ( -e $root/lib/libc.a || -e $root/usr/lib/libc.a ) ]] || continue
                probe_compiler "$driver" direct "$root"
            done
        fi
    done < <({ awk -F/ '$NF ~ /^aarch64.*linux.*g\+\+$/' "$probe_tmp/inventory"; type -P aarch64-linux-gnu-g++; } | sort -u)
    return 0
)

if [[ ${1:-} == --image-probe ]]; then image_probe; exit $?; fi

host_report() {
    local fw_build=${FW_BUILD:-/srv/data/artifacts/petalinux/current/build}
    local fw_source=${FW_SOURCE:-/srv/offline-fw/source}
    local archive elf candidate id image
    local -a roots=()
    local -A seen=()
    printf 'VMware host: %s\nProject directory: %s\n' "$(uname -sm)" "$PWD"
    printf 'Host cross compiler: '; command -v aarch64-linux-gnu-g++ || echo 'not in PATH'
    printf 'FW_BUILD=%s\nFW_SOURCE=%s\n' "$fw_build" "$fw_source"
    for candidate in "$fw_source/include/fw/ipc_header.hpp" "$fw_source/CMakeLists.txt" \
        "$fw_source/third_party/etl/include/etl/string.h" "$fw_source/third_party/fmt/include/fmt/core.h" \
        "$fw_source/third_party/pugixml/src/pugixml.hpp" "$fw_build/CMakeCache.txt"; do
        [[ -r $candidate ]] && echo "found $candidate" || echo "missing $candidate"
    done
    if [[ -r $fw_build/CMakeCache.txt ]]; then
        grep -E '^(CMAKE_(CXX_COMPILER|SYSROOT|TOOLCHAIN_FILE|CXX_FLAGS)|etl_SOURCE_DIR|FMT_SOURCE_DIR|pugixml_SOURCE_DIR):' "$fw_build/CMakeCache.txt"
    fi
    for candidate in "$fw_build/CMakeFiles/fw.dir/flags.make" "$fw_build/build.ninja"; do
        [[ -r $candidate ]] && awk '/(CXX_FLAGS|FLAGS) =/ && /-m(cpu|arch|tune)=/ && !seen[$0]++ {print; if (++n == 3) exit}' "$candidate"
    done
    for archive in "$fw_build/libfw.a" "$fw_build/third_party/fmt/libfmt.a" "$fw_build/third_party/pugixml/libpugixml.a"; do
        if [[ -r $archive ]]; then
            echo "found $archive"
            if command -v readelf >/dev/null; then readelf -hW "$archive" | awk '/Class:|Machine:/{if (!seen[$0]++) print}'; fi
        else echo "missing $archive"; fi
    done
    for elf in "$PWD/build/app.elf" "$fw_build/unit_ipc_header"; do
        if [[ -r $elf ]] && command -v readelf >/dev/null; then echo "$elf"; elf_info "$elf" readelf; fi
    done
    for candidate in CMakeLists.txt build/build.ninja build/CMakeFiles/app.dir/link.txt "$fw_build/CMakeCache.txt"; do
        [[ -r $candidate ]] && grep -nHF -- '-lsstdc++' "$candidate"
    done
    echo 'VMware SDK installers, target loaders, and offline packages:'
    for candidate in /srv /opt /usr/local /var/cache/apt/archives /mnt /media "$HOME"; do
        [[ -d $candidate ]] && roots+=("$candidate")
    done
    find "${roots[@]}" \( -name .git -o -name node_modules -o -name .cache \) -prune -o \
        \( -type f -o -type l \) \( -name 'environment-setup-*' -o -name 'ld-linux-aarch64.so.1' \
        -o -name 'ld-musl-aarch64.so.1' -o "${offline_names[@]}" \) -print 2>/dev/null | \
        sort -u | awk '{print} END {print "VMware search matches:", NR}'

    local -a images=(offline/petalinux-sdk:2026.1 offline/edf-sdk:26.06 offline/petalinux-tools:2026.1
        offline/petalinux-tools:2026.1-vm offline/edf-tools:26.06 cppworkspace-cpp-dev:latest offline/x86-build:proxmox)
    if ! docker image ls --format '{{.Repository}}:{{.Tag}}'; then echo 'RESULT HOST_DOCKER_UNAVAILABLE'; return 1; fi
    for image in "${images[@]}"; do
        printf '\n=== %s ===\n' "$image"
        if ! id=$(docker image inspect -f '{{.Id}}' "$image" 2>/dev/null); then echo 'Image missing locally'; continue; fi
        if [[ -n ${seen[$id]:-} ]]; then echo "Same image as ${seen[$id]}"; continue; fi
        seen[$id]=$image
        if ! docker run --rm --pull=never --network none -i --entrypoint /bin/bash "$image" -s -- --image-probe < "$script_path"; then
            echo "RESULT CONTAINER_PROBE_FAILED | $image"
        fi
    done
}

script_path=$(realpath -- "${BASH_SOURCE[0]}") || exit 1
report=$(mktemp "$PWD/zynq-sdk-report-XXXXXX.log") || exit 1
echo "Checking VMware and local images. Log: $report"
host_report 2>&1 | tee "$report"
status=( "${PIPESTATUS[@]}" )
printf '\nLog: %s\n' "$report"
(( status[0] == 0 && status[1] == 0 ))






































VMware host: Linux x86_64
Project directory: /srv/offline-fw/source/zynq_hello
Host cross compiler: not in PATH
FW_BUILD=/srv/data/artifacts/petalinux/current/build
FW_SOURCE=/srv/offline-fw/source
found /srv/offline-fw/source/include/fw/ipc_header.hpp
found /srv/offline-fw/source/CMakeLists.txt
found /srv/offline-fw/source/third_party/etl/include/etl/string.h
found /srv/offline-fw/source/third_party/fmt/include/fmt/core.h
found /srv/offline-fw/source/third_party/pugixml/src/pugixml.hpp
found /srv/data/artifacts/petalinux/current/build/CMakeCache.txt
CMAKE_CXX_COMPILER:FILEPATH=/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
CMAKE_CXX_FLAGS:STRING=' -O2 -pipe -g -feliminate-unused-debug-types '
CMAKE_TOOLCHAIN_FILE:UNINITIALIZED=/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/share/cmake/OEToolchainConfig.cmake
FMT_SOURCE_DIR:STATIC=/source/third_party/fmt
etl_SOURCE_DIR:STATIC=/source/third_party/etl
pugixml_SOURCE_DIR:STATIC=/source/third_party/pugixml
found /srv/data/artifacts/petalinux/current/build/libfw.a
  Class:                             ELF64
  Machine:                           AArch64
found /srv/data/artifacts/petalinux/current/build/third_party/fmt/libfmt.a
  Class:                             ELF64
  Machine:                           AArch64
found /srv/data/artifacts/petalinux/current/build/third_party/pugixml/libpugixml.a
  Class:                             ELF64
  Machine:                           AArch64
/srv/data/artifacts/petalinux/current/build/unit_ipc_header
/srv/data/artifacts/petalinux/current/build/unit_ipc_header: ELF 64-bit LSB pie executable, ARM aarch64, version 1 (SYSV), dynamically linked, interpreter /lib/ld-linux-aarch64.so.1, BuildID[sha1]=39c86c1f07438bc923363f8acc339b06c6f8fa49, for GNU/Linux 5.15.0, with debug_info, not stripped
  Class:                             ELF64
  Type:                              DYN (Position-Independent Executable file)

    Machine:                           AArch64
  INTERP         0x0002a8 0x00000000000002a8 0x00000000000002a8 0x00001b 0x00001b R   0x1
      [Requesting program interpreter: /lib/ld-linux-aarch64.so.1]
 0x0000000000000001 (NEEDED)             Shared library: [libc.so.6]
 0x0000000000000001 (NEEDED)             Shared library: [ld-linux-aarch64.so.1]
  GNU                  0x00000010	NT_GNU_ABI_TAG (ABI version tag)	    OS: Linux, ABI: 5.15.0
Required symbol versions: GLIBC_2.17 GLIBC_2.34
VMware SDK installers, target loaders, and offline packages:
/srv/offline-fw/ct202/petalinux-sdk/sdk.sh
/srv/offline-fw/ct202/petalinux/workspace/mpsoc/components/yocto/environment-setup-cortexa72-cortexa53-amd-linux
/srv/offline-fw/ct202/petalinux/workspace/mpsoc/images/linux/sdk.sh
/srv/offline-fw/source/practice/zynq_hello/build/lib/ld-linux-aarch64.so.1
VMware search matches: 4
offline/petalinux-tools:2026.1-vm
offline/petalinux-sdk:2026.1
offline/petalinux-tools:2026.1
offline/edf-sdk:26.06
offline/x86-build:proxmox
cppworkspace-cpp-dev:latest
offline/edf-tools:26.06

=== offline/petalinux-sdk:2026.1 ===
cmake version 3.22.1
Some directories were unreadable.
SDK files and package candidates (paths can also refer to host libraries):
/opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/.debug/ld-linux-aarch64.so.1
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/ld-linux-aarch64.so.1
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/libstdc++.so.6
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/lib/libstdc++.so.6
/usr/lib/gcc/x86_64-linux-gnu/11/libstdc++.a
/usr/lib/x86_64-linux-gnu/libc.a
/usr/lib/x86_64-linux-gnu/libm.a
/usr/lib/x86_64-linux-gnu/libstdc++.so.6
Toolchain: /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux -> aarch64-amd-linux
  CC=aarch64-amd-linux-gcc  -mcpu=cortex-a72.cortex-a53+crc -mbranch-protection=standard -fstack-protector-strong  -O2 -D_FORTIFY_SOURCE=2 -Wformat -Wformat-security -Werror=format-security --sysroot=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  CXX=aarch64-amd-linux-g++  -mcpu=cortex-a72.cortex-a53+crc -mbranch-protection=standard -fstack-protector-strong  -O2 -D_FORTIFY_SOURCE=2 -Wformat -Wformat-security -Werror=format-security --sysroot=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  SDKTARGETSYSROOT=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  CFLAGS= -O2 -pipe -g -feliminate-unused-debug-types 
  CXXFLAGS= -O2 -pipe -g -feliminate-unused-debug-types 
  LDFLAGS=-Wl,-O1 -Wl,--hash-style=gnu -Wl,--as-needed  -Wl,-z,relro,-z,now
  PATH=/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/sbin:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/bin:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/sbin:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/../x86_64-petalinux-linux/bin:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux:/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
aarch64-amd-linux-g++ (GCC) 13.4.0
  compiler sysroot: /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  libstdc++.a -> unresolved (libstdc++.a)
  libm.a -> unresolved (libm.a)
  libc.a -> unresolved (libc.a)
  libgcc_eh.a -> /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/lib/aarch64-amd-linux/13.4.0/libgcc_eh.a
  crt1.o -> /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/lib/crt1.o
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lstdc++: No such file or directory
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lm: No such file or directory
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lc: No such file or directory
collect2: error: ld returned 1 exit status
/tmp/tmp.tKNtmmXTVw/dynamic.elf: ELF 64-bit LSB pie executable, ARM aarch64, version 1 (SYSV), dynamically linked, interpreter /lib/ld-linux-aarch64.so.1, BuildID[sha1]=39e17f16b9f65d890d6581c030bad8afce807342, for GNU/Linux 5.15.0, with debug_info, not stripped
  Class:                             ELF64
  Type:                              DYN (Position-Independent Executable file)
  Machine:                           AArch64
  INTERP         0x0002a8 0x00000000000002a8 0x00000000000002a8 0x00001b 0x00001b R   0x1
      [Requesting program interpreter: /lib/ld-linux-aarch64.so.1]
 0x0000000000000001 (NEEDED)             Shared library: [libstdc++.so.6]
 0x0000000000000001 (NEEDED)             Shared library: [libgcc_s.so.1]
 0x0000000000000001 (NEEDED)             Shared library: [libc.so.6]
 0x0000000000000001 (NEEDED)             Shared library: [ld-linux-aarch64.so.1]
  GNU                  0x00000010	NT_GNU_ABI_TAG (ABI version tag)	    OS: Linux, ABI: 5.15.0
Required symbol versions: CXXABI_1.3 CXXABI_1.3.9 GLIBCXX_3.4 GLIBCXX_3.4.9 GLIBCXX_3.4.11 GLIBCXX_3.4.22 GLIBCXX_3.4.32 GLIBC_2.17 GLIBC_2.34
RESULT DYNAMIC_OK | /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux

Toolchain: /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++ -> aarch64-amd-linux
aarch64-amd-linux-g++ (GCC) 13.4.0
  compiler sysroot: /not/exist
  libstdc++.a -> unresolved (libstdc++.a)
  libm.a -> unresolved (libm.a)
  libc.a -> unresolved (libc.a)
  libgcc_eh.a -> unresolved (libgcc_eh.a)
  crt1.o -> unresolved (crt1.o)
  RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
/tmp/tmp.tKNtmmXTVw/probe.cpp:1:10: fatal error: iostream: No such file or directory
    1 | #include <iostream>
      |          ^~~~~~~~~~
compilation terminated.
RESULT DYNAMIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
/tmp/tmp.tKNtmmXTVw/probe.cpp:1:10: fatal error: iostream: No such file or directory
    1 | #include <iostream>
      |          ^~~~~~~~~~
compilation terminated.

Toolchain: /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++ -> aarch64-amd-linux
aarch64-amd-linux-g++ (GCC) 13.4.0
  compiler sysroot: /not/exist
  libstdc++.a -> unresolved (libstdc++.a)
  libm.a -> unresolved (libm.a)
  libc.a -> unresolved (libc.a)
  libgcc_eh.a -> unresolved (libgcc_eh.a)
  crt1.o -> unresolved (crt1.o)
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
/tmp/tmp.tKNtmmXTVw/probe.cpp:1:10: fatal error: iostream: No such file or directory
    1 | #include <iostream>
      |          ^~~~~~~~~~
compilation terminated.
RESULT DYNAMIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
/tmp/tmp.tKNtmmXTVw/probe.cpp:1:10: fatal error: iostream: No such file or directory
    1 | #include <iostream>
      |          ^~~~~~~~~~
compilation terminated.

=== offline/edf-sdk:26.06 ===
cmake version 3.22.1
Some directories were unreadable.
SDK files and package candidates (paths can also refer to host libraries):
/opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/bin/.debug/aarch64-amd-linux-g++
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/.debug/ld-linux-aarch64.so.1
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/ld-linux-aarch64.so.1
/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/libstdc++.so.6
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/lib/libstdc++.so.6
/usr/lib/x86_64-linux-gnu/libstdc++.so.6

Toolchain: /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux -> aarch64-amd-linux
  CC=aarch64-amd-linux-gcc  -mcpu=cortex-a72.cortex-a53+crc -mbranch-protection=standard -fstack-protector-strong  -O2 -D_FORTIFY_SOURCE=2 -Wformat -Wformat-security -Werror=format-security --sysroot=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  CXX=aarch64-amd-linux-g++  -mcpu=cortex-a72.cortex-a53+crc -mbranch-protection=standard -fstack-protector-strong  -O2 -D_FORTIFY_SOURCE=2 -Wformat -Wformat-security -Werror=format-security --sysroot=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  SDKTARGETSYSROOT=/opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  CFLAGS= -O2 -pipe -g -feliminate-unused-debug-types 
  CXXFLAGS= -O2 -pipe -g -feliminate-unused-debug-types 
  LDFLAGS=-Wl,-O1 -Wl,--hash-style=gnu -Wl,--as-needed  -Wl,-z,relro,-z,now
  PATH=/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/sbin:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/bin:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/sbin:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/../x86_64-amdedfsdk-linux/bin:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux:/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux-musl:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
aarch64-amd-linux-g++ (GCC) 13.4.0
  compiler sysroot: /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux
  libstdc++.a -> unresolved (libstdc++.a)
  libm.a -> unresolved (libm.a)
  libc.a -> unresolved (libc.a)
  libgcc_eh.a -> /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/aarch64-amd-linux/13.4.0/libgcc_eh.a
  crt1.o -> /opt/amd-sdk/sysroots/cortexa72-cortexa53-amd-linux/usr/lib/crt1.o
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lstdc++: No such file or directory
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lm: No such file or directory
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lc: No such file or directory
collect2: error: ld returned 1 exit status
/tmp/tmp.gnh3XCboKZ/dynamic.elf: ELF 64-bit LSB pie executable, ARM aarch64, version 1 (SYSV), dynamically linked, interpreter /lib/ld-linux-aarch64.so.1, BuildID[sha1]=86ebe72cd048c3c16e26f1899dae7d0305093cec, for GNU/Linux 5.15.0, with debug_info, not stripped
  Class:                             ELF64
  Type:                              DYN (Position-Independent Executable file)
  Machine:                           AArch64
  INTERP         0x0002a8 0x00000000000002a8 0x00000000000002a8 0x00001b 0x00001b R   0x1
      [Requesting program interpreter: /lib/ld-linux-aarch64.so.1]
 0x0000000000000001 (NEEDED)             Shared library: [libstdc++.so.6]
 0x0000000000000001 (NEEDED)             Shared library: [libgcc_s.so.1]
 0x0000000000000001 (NEEDED)             Shared library: [libc.so.6]
 0x0000000000000001 (NEEDED)             Shared library: [ld-linux-aarch64.so.1]
  GNU                  0x00000010	NT_GNU_ABI_TAG (ABI version tag)	    OS: Linux, ABI: 5.15.0
Required symbol versions: CXXABI_1.3 CXXABI_1.3.9 GLIBCXX_3.4 GLIBCXX_3.4.9 GLIBCXX_3.4.11 GLIBCXX_3.4.22 GLIBCXX_3.4.32 GLIBC_2.17 GLIBC_2.34
  
===

=== offline/petalinux-sdk:2026.1 ===
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lstdc++: No such file or directory
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lm: No such file or directory
/opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lc: No such file or directory
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-petalinux-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
=== offline/edf-sdk:26.06 ===
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/environment-setup-cortexa72-cortexa53-amd-linux
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lstdc++: No such file or directory
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lm: No such file or directory
/opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/libexec/aarch64-amd-linux/gcc/aarch64-amd-linux/13.4.0/ld: cannot find -lc: No such file or directory
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux-musl/aarch64-amd-linux-musl-g++
RESULT STATIC_LINK_FAILED | /opt/amd-sdk/sysroots/x86_64-amdedfsdk-linux/usr/bin/aarch64-amd-linux/aarch64-amd-linux-g++
=== offline/petalinux-tools:2026.1 ===
=== offline/petalinux-tools:2026.1-vm ===
=== offline/edf-tools:26.06 ===
=== cppworkspace-cpp-dev:latest ===
=== offline/x86-build:proxmox ===


===============
mkdir -p "$HOME/sdk-zynqmp-2021.1"

docker run --rm --pull=never --network none \
  --user "$(id -u):$(id -g)" \
  -v "/home/ligdna/zynqmp-2021.1/xilinx-zynqmp-common-v2021.1/sdk.sh:/tmp/sdk.sh:ro" \
  -v "$HOME/sdk-zynqmp-2021.1:/opt/zynqmp-2021.1" \
  --entrypoint /bin/bash offline/petalinux-sdk:2026.1 -ec '
    bash /tmp/sdk.sh -y -d /opt/zynqmp-2021.1
    export PATH=/usr/local/bin:/usr/bin:/bin
    unset CC CXX CFLAGS CXXFLAGS LDFLAGS LD_LIBRARY_PATH SDKTARGETSYSROOT
    set -- /opt/zynqmp-2021.1/environment-setup-*
    if [[ $# != 1 || ! -f "$1" ]]; then
      echo "SDK 설정 파일 확인 필요"; ls -1 /opt/zynqmp-2021.1; exit 1
    fi
    source "$1"
    echo "SDK 경로: $SDKTARGETSYSROOT"
    echo "C++ 컴파일러: $CXX"
    if [[ -z $CXX ]] || ! target=$($CXX -dumpmachine); then
      echo "2021.1 SDK에서 C++ 컴파일러를 실행할 수 없음"; exit 1
    fi
    echo "컴파일 대상: $target"
    [[ $target == aarch64*-linux* ]] || exit 1
    printf "%s\n" "#include <iostream>" "int main() { std::cout << 42; }" > /tmp/check.cpp
    for mode in dynamic static; do
      flags=()
      [[ $mode == static ]] && flags=(-static)
      if $CXX $CXXFLAGS -std=c++17 /tmp/check.cpp $LDFLAGS "${flags[@]}" -o /tmp/check.elf; then
        echo "$mode 빌드 성공"
      else
        echo "$mode 빌드 실패"
      fi
    done
  '

  ====
  You are about to install the SDK to "/opt/zynqmp-2021.1". Proceed [Y/n]? Y
Extracting SDK...............................................................................................................................................................................................................................................................done
Setting it up...done
SDK has been successfully set up and is ready to be used.
Each time you wish to use the SDK in a new shell session, you need to source the environment setup script e.g.
 $ . /opt/zynqmp-2021.1/environment-setup-cortexa72-cortexa53-xilinx-linux
SDK 경로: /opt/zynqmp-2021.1/sysroots/cortexa72-cortexa53-xilinx-linux
C++ 컴파일러: aarch64-xilinx-linux-g++  -mcpu=cortex-a72.cortex-a53 -march=armv8-a+crc -fstack-protector-strong  -D_FORTIFY_SOURCE=2 -Wformat -Wformat-security -Werror=format-security --sysroot=/opt/zynqmp-2021.1/sysroots/cortexa72-cortexa53-xilinx-linux
컴파일 대상: aarch64-xilinx-linux
dynamic 빌드 성공
/opt/zynqmp-2021.1/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-xilinx-linux/gcc/aarch64-xilinx-linux/10.2.0/real-ld: cannot find -lstdc++
/opt/zynqmp-2021.1/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-xilinx-linux/gcc/aarch64-xilinx-linux/10.2.0/real-ld: cannot find -lm
/opt/zynqmp-2021.1/sysroots/x86_64-petalinux-linux/usr/libexec/aarch64-xilinx-linux/gcc/aarch64-xilinx-linux/10.2.0/real-ld: cannot find -lc
collect2: error: ld returned 1 exit status
static 빌드 실패
