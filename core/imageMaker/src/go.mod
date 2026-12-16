module main

go 1.23.0

replace workload-pipeline-mng/components/core/common/utils-api/rabbit-mq => ../../common/utils-api/rabbit-mq

replace workload-pipeline-mng/components/core/common/status => ../../common/status

replace workload-pipeline-mng/components/core/common/utils-api/docker => ../../common/utils-api/docker

replace workload-pipeline-mng/components/core/common/utils-api/mysql => ../../common/utils-api/mysql

replace workload-pipeline-mng/components/core/common/utils-api/mq => ../../../common/utils-api/mq

replace workload-pipeline-mng/components/core/common/utils-api/telegram => ../../common/utils-api/telegram

replace workload-pipeline-mng/components/core/common/function => ../../common/function

replace workload-pipeline-mng/components/core/common/messages => ../../common/messages

replace workload-pipeline-mng/components/core/common/config => ../../common/config

replace workload-pipeline-mng/components/core/imageMaker/src/handler => ./handler

replace workload-pipeline-mng/components/core/imageMaker/lib => ./lib

require (
	workload-pipeline-mng/components/core/common/utils-api/rabbit-mq v0.0.0-00010101000000-000000000000
	workload-pipeline-mng/components/core/imageMaker/src/handler v0.0.0-00010101000000-000000000000

)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/Microsoft/go-winio v0.4.14 // indirect
	github.com/distribution/reference v0.6.0 // indirect
	github.com/docker/docker v27.2.0+incompatible // indirect
	github.com/docker/go-connections v0.5.0 // indirect
	github.com/docker/go-units v0.5.0 // indirect
	github.com/felixge/httpsnoop v1.0.4 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-sql-driver/mysql v1.8.1 // indirect
	github.com/go-telegram-bot-api/telegram-bot-api/v5 v5.5.1 // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.27.1 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/moby/docker-image-spec v1.3.1 // indirect
	github.com/moby/moby/api v1.52.0-alpha.1 // indirect
	github.com/modern-go/concurrent v0.0.0-20180228061459-e0a39a4cb421 // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/opencontainers/go-digest v1.0.0 // indirect
	github.com/opencontainers/image-spec v1.1.1 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/streadway/amqp v1.1.0 // indirect
	github.com/thedevsaddam/gojsonq v2.3.0+incompatible // indirect
	go.opentelemetry.io/auto/sdk v1.1.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.54.0 // indirect
	go.opentelemetry.io/otel v1.37.0 // indirect
	go.opentelemetry.io/otel/metric v1.37.0 // indirect
	go.opentelemetry.io/otel/trace v1.37.0 // indirect
	golang.org/x/sys v0.34.0 // indirect
	google.golang.org/grpc v1.74.2 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	workload-pipeline-mng/components/core/common/config v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/function v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/messages v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/status v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/utils-api/docker v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/utils-api/mysql v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/utils-api/telegram v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/imageMaker/lib v0.0.0-00010101000000-000000000000 // indirect
)
