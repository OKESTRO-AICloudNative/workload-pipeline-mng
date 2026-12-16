# serviceManager

작업(Job) 파이프라인의 종료 단계를 처리하는 컨슈머.

- 진입점: [src/main.go](src/main.go) → RabbitMQ `SERVICE_MANAGE_QUEUE` 소비
