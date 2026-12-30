# JuniorLab 7 배포 목록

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
