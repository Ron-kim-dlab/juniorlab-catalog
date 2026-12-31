# JuniorLab 7 배포 목록

## 7기 실습 환경과 런처 0.4.2

처음 설치할 때는 [Windows 64비트 설치 파일](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/latest/download/JuniorLabSetup.msi) 또는 [Mac 런처](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/latest/download/JuniorLabSetup-Mac.zip)를 받는다. Windows 설치가 끝나면 바탕화면에 RobotLab 그림이 있는 **JuniorLab Launcher** 바로가기가 생긴다. 시작 메뉴의 JuniorLab에서 런처와 시리얼 모니터를 각각 실행할 수 있다.

Windows 설치판을 쓰고 있다면 **업데이트 확인**을 누르고 0.4.2를 받은 뒤 런처를 닫고 다시 연다. 바탕화면과 시작 메뉴의 기본 런처 아이콘도 함께 갱신된다. 직접 지정한 아이콘은 유지한다. Mac에서 Finder 아이콘을 바꾸려면 새 설치용 ZIP을 사용한다.

첫 화면의 **연결 대기**는 정상이다. **A·B·C조 중 우리 조를 선택하면** 교실 미니 PC를 찾는다. 서버가 노트북의 상태를 받으면 **서버 연결됨**과 주소가 표시된다. **서버 미연결**이어도 GitHub, 저장본 또는 내장본으로 수업을 진행할 수 있다. **서버 응답 없음**이 뜨면 교실 Wi-Fi와 서버를 확인한 뒤 **동기화**를 누른다. Windows는 15초마다 연결을 확인한다. Mac은 메뉴를 다시 열거나 **서버 상태 새로고침**을 선택하면 현재 상태가 표시된다.

교사는 [빨간 S 배지가 있는 미니 PC 서버](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/download/server-v0.5.0/JuniorLabServer.exe)를 켜고 **설치팩 받기**를 눌러 수업 전에 모두 받아 둔다. 미니 PC가 없거나 파일이 누락되면 학생 런처는 GitHub와 Arduino 배포처를 조회한다. 처음부터 인터넷이 없는 교실에서는 미리 받은 설치팩과 런처가 필요하다.

서버 0.4.1 이하 버전은 새 실행 파일로 한 번 교체한다. 0.5.0부터 Windows 서버 창이 시작할 때와 15분마다 새 파일을 확인하고 검증해 둔다. 수업이 끝나면 창 아래 **적용 후 재시작**을 누르고 확인한다. 전송 중에는 끝난 뒤 다시 시도한다. 수업 자료와 설치팩은 유지되며 노트북 연결 현황은 초기화된다.

학생은 조 선택 후 **누락 항목 자동 설치**를 누른다. **실습 환경 점검**으로 다시 검사할 수 있다. 실제 보드 연결과 USB 드라이버는 별도로 확인한다. 조별 앱은 각 공개 릴리즈에서 받는다. Mac은 A조만 지원하며 Python 3.10 이상이 필요하다. Arduino IDE, Chrome, Codex 및 시스템 Python은 자동 설치하지 않는다.

camps/7/manifest.json은 miniAuto의 승인 커밋, 태그, ZIP과 Git 번들의 SHA-256 및 최대 크기를 묶어 Ed25519로 서명한다. 공개키만 저장소에 둔다. 개인키는 운영자만 별도 보관한다. 현재 키는 시범 운영용이다.

## 다음 버전 승인

1. miniauto에서 검토한 커밋에 버전 태그를 붙인다. main에서 git archive --format=zip --prefix=miniAuto/ -o ../local/miniauto.zip HEAD 및 git bundle create ../local/miniauto.bundle refs/heads/main 으로 만든다.
2. 같은 태그의 GitHub Release에 위 두 파일을 올린다. 기존 태그의 파일은 바꾸지 않는다.
3. 이 폴더에서 아래 명령의 버전, 커밋과 배포 차수를 바꿔 실행한다. 서명 전 출시 노트와 원본을 확인한다.

```
go run ./cmd/publish -key ../local/pilot.key -artifacts ../local -revision 2 -tag v3.2.3 -commit <승인한_40자리_커밋>
go test ./...
```

4. 변경된 manifest.json만 검토해 main에 반영한다. 서명 유효기간은 생성 후 6개월이다. 이전 정상판으로 되돌릴 때도 높은 차수를 발급한다. 배포용 공개키를 교체하는 경우 양쪽 앱을 다시 빌드한다.

## 범위

서버와 런처가 이 모듈을 형제 경로에서 참조한다. 서명 검증으로 자료 변조를 판별한다. 카탈로그는 사용자 인증이나 Windows 코드 서명 기능을 제공하지 않는다. 실습 자료에는 공개가 허가된 코드만 추가한다.

## 서버 배포 경로

`server/stable.json`은 Windows 미니 PC 서버 전용 서명 목록이다. 서버는 내장된 `server-public.hex` 공개키로 확인한 버전에 맞춰 `server-v<버전>` 릴리즈에서 JuniorLabServer.exe를 받는다. 서버 릴리즈는 학생 런처용 Latest와 독립적으로 게시한다.

## 주니어랩 시작하기

[Windows 실행 파일](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/latest/download/JuniorLabLauncher.exe) · [Mac 압축 파일](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/latest/download/JuniorLabSetup-Mac.zip) · [릴리즈 정보](https://github.com/Ron-kim-dlab/juniorlab-catalog/releases/latest)

Windows에서는 실행 파일을 열고, Mac에서는 ZIP을 푼 뒤 앱을 연다. 보안 경고가 나타나면 멘토에게 문의한다. 처음 실행할 때 조를 선택하면 문서 폴더의 주니어랩 아래에 자료가 준비된다. 개인 실습은 Workspace/miniAuto에서 한다.

런처는 처음 조별 자료를 준비한 뒤 새 버전을 자동으로 확인한다. 조 선택 전에도 **업데이트 확인**을 직접 누를 수 있다. 업데이트를 선택한 뒤 앱을 닫고 같은 실행 파일을 다시 열면 적용된다. 교실 서버를 먼저 찾고 연결되지 않으면 공개 GitHub에서 직접 받는다. 학생 PC에 GitHub 로그인, GitHub CLI 또는 Git 설치가 필요하지 않다.

이 저장소의 최신 정식 릴리즈는 런처 배포에 사용한다. launcher-v로 시작하는 버전 태그에 두 운영체제용 파일과 서명된 launcher.json을 함께 게시한다. launcher-public.hex는 소프트웨어 검증용 공개키다. 수업 자료와 런처는 각각 별도 키로 검증한다.

## 설치팩 관리

서버의 설치팩 받기와 런처의 자동 설치는 서명된 [설치 목록](lab/stable.json)을 사용한다. 서버는 GitHub에서 확인하고 런처는 교실 서버를 우선한다. 연결이 끊기면 마지막 검증본 또는 내장본을 쓴다. 정상 파일을 재사용하고 교체 시 관리 대상별로 이전 버전을 최대 5개까지 보관한다. 학생의 Workspace는 별도다.

배포 담당자는 lab/versions.json과 패키지 정의 및 Arduino 인덱스를 함께 갱신한다. 학생용 ZIP을 검증한 후 아래 명령으로 이전보다 큰 리비전을 서명한다. 개인키는 저장소 밖에서 관리한다.

    go run ./cmd/sign-packages -key <private-key-path> -dist <student-dist> -serial <Serial.zip> -revision <next>

    go test ./...
