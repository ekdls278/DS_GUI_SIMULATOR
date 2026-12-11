# Windows A → Zynq C → Windows B 단방향 TCP 시험

PC A가 보낸 4,096바이트를 PC B까지 그대로 전달한다. 보드 앱은 FW 수신 콜백에서 `Manager::TaskSend("Forward", message)`를 한 번 호출한다. Forward Task는 받은 핸들을 `Manager::IpcSend("ToB", ...)`로 전송한다. B의 수신기가 원본 4,096바이트와 매번 비교한다. 측정 단위는 사용자 데이터의 Mbps(1 Mbps = 1,000,000 bit/s)다. FW 헤더 32바이트와 TCP/IP·이더넷 오버헤드는 제외한다.

## 1. 보드 앱 준비

1. VMware Linux에 압축을 풀고 프로젝트 폴더에서 `./build.sh`를 실행한다. 기존 AArch64 `libfw.a`를 사용한다. 기본 FW 소스 경로는 `/srv/offline-fw/source`, 빌드 경로는 `/srv/data/artifacts/petalinux/current/build`다.
2. `relay.xml`에서 첫 번째 remote IP를 **PC A의 실제 IPv4 주소**, 두 번째 remote IP를 **PC B의 실제 IPv4 주소**로 바꾼다. 보드는 TCP 19420에서 A의 연결을 받고, B의 TCP 19421로 접속한다.
3. 빌드가 성공하면 `build/app.elf`와 방금 편집한 `relay.xml` 두 파일을 보드의 같은 폴더에 복사한다. 예를 들어 다음과 같이 복사한다.

   ```bash
   scp build/app.elf relay.xml 계정@보드IP:~/
   ```

## 2. B → C → A 순서로 실행

두 Windows PC에는 `windows/fwbench.exe`를 복사한다. Windows x64 콘솔 프로그램이며 Python이나 Go 설치가 필요 없다. PowerShell에서 실행 파일이 있는 폴더로 이동한다.

**PC B에서 수신 대기**

```powershell
.\fwbench.exe receive
```

**보드 C에서 중계 시작**

```bash
./app.elf relay.xml
```

**PC A에서 송신**. B 화면에 `CONNECTED`가 뜬 뒤 시작한다. 아래 주소는 실제 보드 IP로 바꾼다.

```powershell
.\fwbench.exe send -to 192.168.1.30:19420 -rates 10,50,100,200,400 -seconds 30 -text "TEST"
```

`-text`는 입력 문자열의 UTF-8 바이트를 반복해 4,096바이트를 만든다. 정확한 사용자 데이터를 보내려면 `-text "TEST"` 자리에 `-file .\payload.bin`을 지정한다. 파일 크기는 정확히 4,096바이트여야 한다. 속도 목록과 각 단계 시간을 바꿔서 반복할 수 있다. 시험 사이에 B와 C는 계속 켜 둔다. C와 B는 Ctrl+C로 종료한다.

## 3. 어느 속도까지 처리했는지 읽기

B 콘솔과 현재 폴더의 `results.csv`에 속도별 결과가 기록된다. 같은 run 번호를 세 장비에서 비교한다.

| 열 또는 출력 | 의미 |
|---|---|
| target_Mbps | PC A가 시도한 사용자 데이터 전송률 |
| A_Mbps | A가 소켓에 데이터를 쓴 실제 속도. TCP가 밀려 느려진 시간도 포함한다. |
| B_Mbps | B가 받은 고유한 데이터 메시지 수 × 4096 × 8 ÷ 측정 시간 ÷ 1,000,000 |
| expected / unique / missing | 보낼 예정이었던 개수 / 수신한 고유 개수 / 누락 개수 |
| sequence_errors / corrupt | 중복·역순 등 순번 오류 / 원본과 바이트가 다른 메시지 수 |
| C_RX_to_task | 보드의 FW 수신 콜백까지 도달한 개수·속도, TaskSend가 거절한 횟수 |
| C_task_to_IPC | 송신 Task에서 처리한 개수·속도, IpcSend가 거절한 횟수. 최종 도착은 B에서 확인한다. |

기본 PASS 기준은 시작·종료 프레임이 도착하고, 누락·순번 오류·내용 오류가 0이며, A와 B 실측 속도가 각각 목표의 98% 이상인 경우다. A와 B는 각자의 단조 시계로 시간을 재므로 시각 동기화가 필요 없다. 제어 프레임은 처리량 데이터 개수에서 제외한다. 결과가 없거나 INCOMPLETE / NO_END가 나오면 그 단계는 통과로 집계하지 않는다.

먼저 10 → 50 → 100 Mbps로 연결을 확인하고, 이후 링크 속도에 맞춰 목표를 올린다. 예를 들어 200에서 통과하고 400에서 실패하면 250, 300, 350으로 좁힌다. 경계 근처에서는 같은 속도를 60초씩 3회 시험하고 모두 통과한 최고 실측 단계를 기록한다. 이 값은 A·네트워크·C의 수신/Task/송신·B를 모두 포함한 단방향 처리량이다. PC 쪽 한계가 의심되면 A가 B의 IP:19421에 직접 보내는 대조 시험도 같은 옵션으로 수행할 수 있다. 이때 C를 먼저 종료해 B의 기존 TCP 연결을 해제한다.

## 환경이 다를 때

- `build.sh`는 기존 PetaLinux SDK, 라이브러리 및 헤더를 읽기 전용으로 연결하며, 정적 AArch64 ELF인지를 확인한다. FW 소스나 빌드 경로가 다르면 `FW_SOURCE`, `FW_BUILD`로 지정한다. ETL·fmt·pugixml 헤더가 다른 위치에 있으면 원본 FW와 같은 버전의 `ETL_INCLUDE` (etl/string.h의 상위 루트), `FMT_INCLUDE` (fmt/core.h의 상위 루트), `PUGI_INCLUDE` (pugixml.hpp가 있는 폴더)를 지정한다.
- 보드에서 앞서 발생한 GLIBC 오류가 다시 보이면 VMware에서 `file build/app.elf`를 확인한다. 정적 라이브러리가 SDK에 빠져 있거나 SDK와 Linux 5.10 보드의 커널 기준이 맞지 않으면, 보드 rootfs에 맞는 SDK로 FW와 앱을 함께 빌드해야 한다.
- 이 시험은 실제 FW 메시지 풀을 초기화한다. 이전 Hello World와 달리 풀의 메모리 예산이 중요하다. FW 기본 버퍼 설정은 약 1 GiB이므로 보드 가용 RAM을 확인한다. 용량 조정은 FW 빌드에서 수행하고, 그 빌드의 libfw.a와 CMakeCache.txt를 함께 사용한다.
- B에서 CONNECTED가 뜨지 않으면 relay.xml의 B 주소와 B의 TCP 19421 인바운드 방화벽 규칙을 확인한다. A만 접속하지 못하면 relay.xml의 첫 번째 remote에 지정한 A 주소와 보드 19420을 확인한다.
