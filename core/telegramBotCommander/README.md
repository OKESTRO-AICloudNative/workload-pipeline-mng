# telegramBotCommander

플랫폼 사용자를 위한 **Telegram 봇 명령 인터페이스**.

사용자가 Telegram으로 보낸 슬래시 명령을 수신해 플랫폼 정보(크레딧·작업 상태·서버 등)를 조회하여 응답한다.
다른 컴포넌트가 알림을 *발신*할 때 쓰는 `core/common/utils-api/telegram` 유틸과 달리, 이 서비스는 사용자 명령을 *수신*하는 인터페이스다.

## 동작

- 진입점: [src/main.go](src/main.go) → `lib.TelegramBotCommander()` ([src/lib/lib.go](src/lib/lib.go))
- `tgbotapi.GetUpdatesChan` long-poll 루프로 메시지를 받아 명령을 분기 처리한다.

## 지원 명령

| 명령 | 설명 |
|------|------|
| `/check` | 헬스 체크 (봇 응답 확인) |
| `/help` | 명령 안내 |
| `/credits {project}` | 프로젝트 단위 잔여 크레딧 확인 |
| `/info {t_no}` | 입력 `t_no`의 상태 정보 확인 |
| `/status {project}` | 프로젝트 단위 최종 상태 정보 확인 |
| `/server` | 사용자 단위 최종 사용 서버 정보 확인 |
