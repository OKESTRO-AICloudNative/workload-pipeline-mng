package config

// ///////////////////////////////////////////////
// Common - inner container. (not origin path)
// ///////////////////////////////////////////////
var BASE_DIR = "/data/workload-pipeline-mng/"

// var BASE_DIR = "/data/dev-ketiops-msa/"

// ////////////////////////////////////////
// LogPath
// ////////////////////////////////////////
var BASE_LOG_PATH = BASE_DIR + "{PROJECT}" + "/" + "logs" + "/" + "{subPath}" + "/" + "{ID}" + "/"
var BASE_LOG_FILE_PATH = BASE_DIR + "{PROJECT}" + "/" + "logs" + "/" + "{subPath}" + "/" + "{ID}" + "/" + "{TNO.txt}"
