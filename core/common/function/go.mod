module workload-pipeline-mng/components/core/common/function

go 1.23

replace workload-pipeline-mng/components/core/common/status => ../status

replace workload-pipeline-mng/components/core/common/config => ../config

require (
	workload-pipeline-mng/components/core/common/config v0.0.0-00010101000000-000000000000
	workload-pipeline-mng/components/core/common/status v0.0.0-00010101000000-000000000000
)
