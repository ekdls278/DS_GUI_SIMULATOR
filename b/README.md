# AFE_FCNT

COMMON/fw 소스를 사용하는 C++17 앱이다. main.cpp에서 app.cpp의 RunApp을 호출해 FW의 20바이트 헤더 생성과 길이 검증을 수행한다. 네트워크 연결이나 XML 파일은 필요 없다.

## VMware에서 Zynq용으로 빌드

1. VMware에 현재 COMMON/fw 소스를 복사한다. include, src, third_party, tests 등 원본 디렉터리 구성을 유지한다. 기존 build는 복사하지 않아도 된다.
2. 해당 fw 루트에서 AFE_FCNT.zip을 풀어 fw/AFE_FCNT/main.cpp가 되게 한다. fw와 AFE_FCNT를 같은 부모 아래 나란히 두어도 된다.
3. AFE_FCNT 폴더에서 실행한다.

```bash
bash build.sh
file build-zynq/AFE_FCNT.elf
```

이전 VMware 환경의 Docker 이미지 offline/petalinux-sdk:2026.1과 설치된 2021.1 SDK를 사용한다. SDK 설치 위치가 다르면 아래처럼 지정한다.

```bash
SDK_2021=/opt/zynqmp-2021.1 bash build.sh
```

FW가 다른 경로에 있으면 FW_SOURCE에 FW 소스 루트를 지정한다. SDK 설치용 tar.gz 파일은 매번 필요하지 않다.
기존 /srv/data/artifacts/petalinux/current/build/CMakeCache.txt가 있으면 FW의 숫자 및 불리언 설정만 가져온다. FW_BUILD로 해당 캐시의 상위 디렉터리를 지정할 수 있다.
캐시가 없으면 새 빌드에서 FW 기본 설정을 사용한다. 메모리 풀 기본 예산은 약 1GiB이므로 실제 Task 앱을 개발할 때 보드 메모리에 맞는 값을 확인한다.

## 결과 확인

- build-zynq/fw-build/libfw.a는 이 앱과 함께 컴파일한 AArch64용 정적 라이브러리다.
- build-zynq/AFE_FCNT.elf는 보드에 복사할 실행 파일이다. FW 코드는 실행 파일에 링크된다. 보드 OS의 동적 런타임 라이브러리는 필요하다.
- 스크립트가 ELF64, AArch64와 동적 로더 경로를 검사하고 필요한 라이브러리와 심볼 버전을 출력한다.

보드 시험 디렉터리에서 실행한다.

```bash
chmod +x AFE_FCNT.elf
./AFE_FCNT.elf
```

예상 출력은 `AFE_FCNT: header=20 payload=4096 frame=4116 PASS`다.

## 소스 추가

CMakeLists.txt의 add_executable 안에 새 .cpp 파일의 상대 경로를 한 줄씩 적고 다시 bash build.sh를 실행한다. 헤더는 소스에서 include한다. 같은 빌드 디렉터리에서는 변경된 소스와 의존 대상만 다시 빌드한다. SDK나 FW 소스 트리를 교체하면 기존 build-zynq를 별도 이름으로 보관하고 새로 시작한다.

## Linux PC 자체에서 실행할 경우

보드용 SDK를 활성화하지 않은 Linux 개발 셸에서 CMake 3.20 이상과 C++17 컴파일러로 빌드한다. 출력은 별도 디렉터리에 생성된다.

```bash
cmake -S . -B build-host -DCMAKE_BUILD_TYPE=Release
cmake --build build-host --target AFE_FCNT --parallel 2
./build-host/AFE_FCNT.elf
```
