package main

import (
	"log"
	"os"
	"sync"

	lib "workload-pipeline-mng/components/core/telegramBotCommander/lib"
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")
}

var wg sync.WaitGroup

func init() {
	wg.Add(1)
}

func main() {

	log.Println("== Telegram Bot Commander ==")

	// telegram bot
	go lib.TelegramBotCommander()

	wg.Wait()
}
