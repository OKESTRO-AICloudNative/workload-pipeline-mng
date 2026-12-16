module main

go 1.23.0

replace workload-pipeline-mng/components/core/common/config => ../../common/config

replace workload-pipeline-mng/components/core/common/messages => ../../common/messages

replace workload-pipeline-mng/components/core/common/status => ../../common/status

replace workload-pipeline-mng/components/core/common/utils-api/rabbit-mq => ../../common/utils-api/rabbit-mq

replace workload-pipeline-mng/components/core/common/utils-api/mysql => ../../common/utils-api/mysql

replace workload-pipeline-mng/components/core/common/utils-api/docker => ../../common/utils-api/docker

replace workload-pipeline-mng/components/core/common/utils-api/k8s => ../../common/utils-api/k8s

replace workload-pipeline-mng/components/core/common/utils-api/telegram => ../../common/utils-api/telegram

replace workload-pipeline-mng/components/core/serviceManager/src/service_manager => ./handler

require (
	workload-pipeline-mng/components/core/common/utils-api/rabbit-mq v0.0.0-00010101000000-000000000000
	workload-pipeline-mng/components/core/serviceManager/src/service_manager v0.0.0-00010101000000-000000000000
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/go-sql-driver/mysql v1.8.1 // indirect
	github.com/go-telegram-bot-api/telegram-bot-api/v5 v5.5.1 // indirect
	github.com/streadway/amqp v1.1.0 // indirect
	github.com/thedevsaddam/gojsonq v2.3.0+incompatible // indirect
	workload-pipeline-mng/components/core/common/messages v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/status v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/utils-api/mysql v0.0.0-00010101000000-000000000000 // indirect
	workload-pipeline-mng/components/core/common/utils-api/telegram v0.0.0-00010101000000-000000000000 // indirect
)
