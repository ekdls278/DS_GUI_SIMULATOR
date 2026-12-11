# Zynq TCP 중계 성능 시험

Windows PC A가 목표 Mbps로 메시지를 보내면 Zynq 보드 C가 libfw.a로 수신하고, 송신 Task에 한 번 전달한 뒤 Windows PC B로 보낸다. PC B가 메시지 개수, 순번, 내용과 실제 수신 속도를 검사한다.

## 다운로드 및 실행

1. [최신 Windows x64 모의기 ZIP](packages/FW-Socket-Monitor-Windows-x64-Batch.zip)을 풀고 두 Windows PC에서 각각 `FW-Socket-Monitor.exe`를 실행한다. 소켓별 목표 대역폭을 설정한 뒤 체크박스로 골라 함께 시작할 수 있다.
2. ZIP의 `board/`에서 `./build.sh`를 실행한다. VMware에 있는 AArch64용 `libfw.a`, 동일한 빌드 설정·헤더·의존 라이브러리, Docker SDK를 사용한다. `relay.xml`에서 A와 B의 주소를 설정하고 `build/app.elf`와 XML을 보드로 복사한다.
3. B에서 수신 서버를 연결(대기)하고 C에서 `./app.elf relay.xml`을 실행한다. A에서 보드에 연결한 후 송신 소켓을 체크하고 **선택 시험 시작**을 누른다. [소켓 설정 및 결과 읽는 법](fw_socket_simulator/사용안내.md)

| 구성 | 소스 | 배포본 |
|---|---|---|
| Windows GUI 모의기와 가변 크기 보드 중계 앱 | [GUI](fw_socket_simulator/source/) · [보드 앱](fw_socket_simulator/board/) | [최신 GUI ZIP](packages/FW-Socket-Monitor-Windows-x64-Batch.zip) · [이전 GUI ZIP](packages/archive/FW-Socket-Monitor-Windows-x64.zip) |
| 4,096바이트 TCP 명령행 시험 | [송수신기와 중계 앱](zynq_tcp_bench/) | [CLI ZIP](packages/zynq_tcp_bench.zip) |
| FW 함수 호출을 확인하는 Hello World | [CMake 예제](zynq_hello/) | [Hello World ZIP](../zynq_hello.zip) |

## 중계 동작 검증

`FromA`의 수신 콜백이 유효한 메시지에 대해 `TaskSend("Forward", message)`를 한 번 호출한다. Forward Task는 `OnMissionMessage`에서 `IpcSend("ToB", ...)`로 전송한다. FW가 송신을 받아들였는지는 C의 로그에서, 최종 도착과 내용 일치는 B의 결과에서 확인한다. [중계 코드](fw_socket_simulator/board/src/main.cpp)

아래는 최신 GUI와 같은 송수신 엔진, CMake로 새로 빌드한 중계 앱, x86-64용 libfw.a를 사용한 Linux 로컬 TCP 시험 결과다. 각 시험은 3초 동안 수행했다.

| 데이터 크기 | 시험 필드 Endian | 목표 Mbps | C 수신 / 송신 Task 처리 / B 수신 | 거절·누락·손상 |
|---|---|---:|---|---|
| 4,096 B | Little | 10 | 915 / 915 / 915 | 모두 0 |
| 7,000 B | Big | 50 | 2,678 / 2,678 / 2,678 | 모두 0 |

실제 Cortex-A53에서의 실행과 최대 처리량은 해당 보드에서 측정해야 한다. 보드 경유 시험에서는 양쪽 GUI의 형식을 **Zynq FW**로 맞춘다.

## 헤더 버전

이번 배포는 32바이트 FW 헤더를 사용한다. 20바이트 전환은 설계 검토 단계다. 새 필드 배치와 Endian이 확정되면 FW 공통 헤더의 길이 해석 및 송신 길이 계산, 보드 앱의 시험 필드 접근, 모의기의 인코딩·디코딩을 함께 맞춰야 한다.
