module workload-pipeline-mng/components/core/common/utils-api/mysql

go 1.23.0

replace workload-pipeline-mng/components/core/common/messages => ../../messages

replace workload-pipeline-mng/components/core/common/status => ../../status

replace workload-pipeline-mng/components/core/common/config => ../../config

require (
	github.com/go-sql-driver/mysql v1.8.1
	github.com/thedevsaddam/gojsonq v2.3.0+incompatible
	workload-pipeline-mng/components/core/common/messages v0.0.0-00010101000000-000000000000
	workload-pipeline-mng/components/core/common/status v0.0.0-00010101000000-000000000000
)

require filippo.io/edwards25519 v1.1.0 // indirect
