package main

import (
	"log"
	"os"
	"sync"

	f "workload-pipeline-mng/components/core/common/function"
	handler "workload-pipeline-mng/components/core/communicator/src/handler"

	"github.com/gin-gonic/gin"
)

const SERVICE_PORT = ":9000"

var wg sync.WaitGroup

func init() {
	os.Setenv("TZ", "Asia/Seoul")

	wg.Add(2)
}

// JSON Middleware is to set all types of request are JSON.
func JSONMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Writer.Header().Set("Content-Type", "application/json")
		ctx.Next()
	}
}

func newServer() *gin.Engine {
	router := gin.Default()
	router.Use(JSONMiddleware())

	// general handler
	router.POST("/submit", handler.SubmitHandler)
	router.POST("/execution", handler.ExecutionHandler)

	router.POST("/users", handler.UserInfoHandeler)
	router.POST("/projects", handler.ProjectInfoHandeler)

	router.POST("/test", handler.EchoTestHandler)

	return router
}

func main() {
	log.Println(f.GetTimeAndFormat("second"))

	newServer().Run(SERVICE_PORT)

	wg.Wait()
}
