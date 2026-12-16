module workload-pipeline-mng/components/core/common/utils-api/telegram

go 1.23.0

replace workload-pipeline-mng/components/core/common/status => ../../status

require (
	github.com/go-telegram-bot-api/telegram-bot-api/v5 v5.5.1
	workload-pipeline-mng/components/core/common/status v0.0.0-00010101000000-000000000000
)
