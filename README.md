# workload-pipeline-mng

사용자 프로젝트를 컨테이너 이미지로 빌드하고 Kubernetes에 배포하는 ML/추론 운영 플랫폼의 백엔드입니다.

## 구성

| 경로 | 내용 |
|------|------|
| `core/communicator` | REST 진입점 |
| `core/imageMaker` | 사용자 프로젝트 이미지 빌드 |
| `core/imagePusher` | 이미지 검증 및 레지스트리 푸시 |
| `core/deployManager` | Kubernetes 파드 배포 |
| `core/serviceManager` | 실행 종료 처리 |
| `core/workspaceChecker` | 파드 상태 확인 및 정리 |
| `core/telegramBotCommander` | 텔레그램 봇 명령 인터페이스 |
| `core/common` | 메시지 구조체, 상태 코드, MQ · DB · k8s · 텔레그램 공통 모듈 |
| `db` | 테이블 스키마 |
| `k8s` | 초기 설정 및 배포 yaml |
| `tools` | RabbitMQ, 모니터링 설치 도구 |
| `utility` | 작업 디렉터리 초기화, 샘플 입력 생성 스크립트 |
| `test` | API 테스트용 Postman 컬렉션 |
| `docs` | 기술 문서, 명세, 설치 가이드 |


## 요구 사항

- Go 1.23 이상, Docker, make
- Kubernetes 클러스터 (GPU를 쓰려면 NVIDIA device plugin)
- MySQL, RabbitMQ, 사설 Docker Registry
- NFS 공유 스토리지 (모든 컴포넌트가 `/data/workload-pipeline-mng`로 마운트)

## 설치 및 실행

### 1. 인프라 준비

```bash
# RabbitMQ (AMQP 31011, 관리 UI 31012 NodePort)
kubectl apply -f tools/rabbit-mq/k8s-deploy.yaml

# DB 스키마
for f in db/*.sql; do mysql -h <DB_HOST> -u <DB_USER> -p <DB_NAME> < "$f"; done

# 작업 디렉터리 (NFS 경로에서 실행, 스크립트의 PROJECT_NAME 수정)
bash utility/initDirectories/initDir.sh
```

### 2. Kubernetes 초기 설정

```bash
kubectl apply -f k8s/init/namespace/namespace.yaml
kubectl apply -f k8s/init/rbac/rbac.yaml
kubectl apply -f k8s/init/storageclass/sc.yaml
```

> 배포 yaml의 namespace(`dev-workload-pipeline-mng`)와 `core/common/utils-api/k8s/config.go`의 `NAMESPACE`가 서로 같아야 합니다.

### 3. Secret 생성

`k8s/init/secret/`은 저장소에 포함하지 않습니다. 환경에 맞게 직접 만들어야 합니다.

| Secret | 키 |
|---|---|
| `dev-workload-pipeline-mng-mysql-secret` | `DB_HOST`, `DB_NAME`, `DB_USER`, `DB_PASS` |
| `dev-workload-pipeline-mng-mq-secret` | `MQ_IP`, `MQ_PORT`, `MQ_USER`, `MQ_PW` |
| `dev-workload-pipeline-mng-rest-secret` | `REST_ADDRESS`, `COMMUNICATOR_PORT`, `SERVICE_MANAGER_PORT` |
| `dev-workload-pipeline-mng-telegram-secret` | `BOT_NAME`, `BOT_TOKEN`, `CHAT_ID` |
| `dev-workload-pipeline-mng-docker-secret` | `REPOSITORY_1_ADDR`, `REPOSITORY_USERNAME`, `REPOSITORY_PW` |
| `ketiops-msa-repo` | 레지스트리 pull 인증 (`docker-registry` 타입) |

```bash
kubectl -n dev-workload-pipeline-mng create secret generic dev-workload-pipeline-mng-mysql-secret \
  --from-literal=DB_HOST=<host:port> --from-literal=DB_NAME=<db> \
  --from-literal=DB_USER=<user> --from-literal=DB_PASS=<password>

kubectl -n dev-workload-pipeline-mng create secret docker-registry ketiops-msa-repo \
  --docker-server=<registry:port> --docker-username=<user> --docker-password=<password>
```

나머지 Secret도 같은 방식으로 만듭니다.

### 4. 빌드 및 이미지 푸시

각 컴포넌트의 `Makefile`에서 `repository_url`, `tag`를 환경에 맞게 수정합니다.

```bash
# 개별 컴포넌트
cd core/communicator && make build && make push-image

# 전체 컴포넌트
cd core && bash build_all.sh
```

`make build`는 Go 바이너리를 빌드(linux/amd64, `CGO_ENABLED=0`)한 다음 Docker 이미지를 만듭니다.

### 5. 배포

`k8s/deploy/*.yaml`의 `image`, NFS `server`/`path`, `nodeSelector`를 환경에 맞게 수정한 뒤 배포합니다.

```bash
cd k8s/deploy
bash run.sh        # [a] apply / [d] delete / [r] re-apply 와 대상 컴포넌트를 선택
# 또는
kubectl apply -f communicator.yaml
```

- imageMaker와 imagePusher는 `REPOSITORY_NO` 환경변수로 담당 큐를 구분합니다. 제출 메시지의 `server` 값이 이 번호와 대응합니다.
- workspaceChecker는 대상 노드 정보를 `src/input/inferenceServer.json`에서 읽습니다.

## API 사용법

모든 요청은 `POST`, JSON이며 `status` 필드로 동작을 지정합니다. 전체 예시는 `test/ketiops-msa_BASE_v0.4.postman_collection.json`에 있습니다.

| Endpoint | `status` 값 |
|---|---|
| `/users` | `USER_CREATION`, `USER_MODIFY`, `USER_DELETION`, `USER_ACCESS` |
| `/projects` | `PROJECT_CREATION`, `PROJECT_MODIFY`, `PROJECT_DELETION` |
| `/submit` | `SUBMIT_START`, `SUBMIT_COMPLETE`, `SUBMIT_STOP`, `SUBMIT_CANCEL`, `SUBMIT_ERROR`, `SUBMIT_PAUSE`, `SUBMIT_RESUME`, `SUBMIT_RESTART`, `SUBMIT_RATE` |
| `/execution` | `EXECUTION_REQUEST`, `EXECUTION_CANCEL` |
| `/test` | 에코 (연결 확인) |

### 기본 사용 순서

```bash
ADDR=http://<communicator-host>:<port>

# 1) 프로젝트, 사용자 등록
curl -X POST $ADDR/projects -d '{"name":"test","start_time":"2025-01-01_00:00:00","end_time":"2026-12-31_23:59:59","timeout":"3600","activation":"Y","resources":"[\"CPU\",\"GPU\"]","status":"PROJECT_CREATION"}'
curl -X POST $ADDR/users -d '{"id":"user01","project":"test","name":"사용자","hash":"<hash>","type":"challenger","credit":"10","activation":"Y","status":"USER_CREATION"}'

# 2) 제출 시작 → 응답의 msg 필드로 t_no 반환
curl -X POST $ADDR/submit -d '{
  "id":"user01","project":"test",
  "path":"/data/workload-pipeline-mng/test/submit/user01/<submit_time>","file_name":"user01.tar",
  "type":"source","server":"1","auto_start":"N",
  "args":{
    "runtime":{"language":"python","lang_version":"3.12","baseimage":"python:3.12-alpine","install_packages":""},
    "workpath":{"base_path":"/data/workload-pipeline-mng/dataset","user_work_path":"/home/aimsa/dataset","user_tmp_path":"/home/aimsa/tmp"},
    "resources":{"resource_type":"G","vram":"3"},
    "service":{"ports":[{"random_flag":"Y","name":"web","protocol":"TCP","container_port":8080}]}
  },
  "status":"SUBMIT_START"}'

# 3) 파일 업로드 후 제출 완료 → 이미지 생성/검증 진행
curl -X POST $ADDR/submit -d '{"id":"user01","project":"test","status":"SUBMIT_COMPLETE"}'

# 4) 검증 완료(VALIDATE_COMPLETE) 후 실행 요청
curl -X POST $ADDR/execution -d '{"id":"user01","project":"test","status":"EXECUTION_REQUEST"}'

# 5) (선택) 실행 취소
curl -X POST $ADDR/execution -d '{"id":"user01","project":"test","t_no":"<t_no>","status":"EXECUTION_CANCEL"}'
```

- `type`: `source`(소스로 이미지 생성) 또는 `image`(이미지 파일 제출)
- `runtime.language`: `python`, `golang`, `R`
- `resources.resource_type`: `N`(CPU), `G`(물리 GPU), `M`(MIG), `A`(아무 GPU). 꼭 넣어야 하며, `vram`은 최소 VRAM(GB)입니다.
- 이미지는 `{REPOSITORY_1_ADDR}/{project}/...`로 푸시됩니다. 레지스트리에 `project`와 같은 이름의 프로젝트가 있어야 합니다.
- `service.ports`: 외부 노출 포트입니다. 생략할 수 있고, `random_flag`가 `N`이면 `node_port`를 직접 지정합니다.
- 진행 상태와 결과는 Telegram 알림으로 받거나, 봇 명령으로 조회합니다.

### Telegram 봇 명령

| 명령 | 설명 |
|---|---|
| `/check` | 봇 응답 확인 |
| `/help` | 명령 안내 |
| `/credits {project}` | 프로젝트별 잔여 크레딧 |
| `/info {t_no}` | 작업 상태 정보 |
| `/status {project}` | 프로젝트별 최종 상태 |
| `/server` | 사용자별 최종 사용 서버 |

## 라이선스

이 저장소는 [GNU LGPL-3.0](LICENSE)을 따릅니다. 네트워크 서비스로 활용하는 경우에는 AGPL-3.0 조건으로 보완하는 과제 공통 이중 라이선스 정책을 따르며, 유료 서비스로 활용하려면 별도로 협의해 주세요.

다음 파일은 외부 프로젝트의 설정 파일을 수정한 것으로, 원본의 라이선스를 따릅니다.

| 파일 | 출처 | 라이선스 |
|---|---|---|
| `tools/monitoring/dcgm-exporter.yaml`<br>`tools/monitoring/service-monitor.yaml` | [NVIDIA/dcgm-exporter](https://github.com/NVIDIA/dcgm-exporter) | [Apache-2.0](tools/monitoring/LICENSE-APACHE-2.0) |
| `tools/monitoring/kube-prometheus-stack.values` | [prometheus-community/helm-charts](https://github.com/prometheus-community/helm-charts) | [Apache-2.0](tools/monitoring/LICENSE-APACHE-2.0) |
| `tools/rabbit-mq/config/rabbitmq.conf` | [rabbitmq/rabbitmq-server](https://github.com/rabbitmq/rabbitmq-server) | [MPL-2.0](https://www.mozilla.org/MPL/2.0/) |

## 사사

이 연구는 2026년도 정부(과학기술정보통신부)의 재원으로 정보통신기획평가원의 지원을 받아 수행되었습니다. (RS-2026-25507506, AI반도체 특화 클라우드 네이티브 SW 스택 및 모델 허브 기술 개발)
