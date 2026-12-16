package main

import (
	"log"
	"os"

	mq "workload-pipeline-mng/components/core/common/utils-api/rabbit-mq"
	lib "workload-pipeline-mng/components/core/deployManager/src/lib"
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")
}

func main() {

	// connect to MQ
	conn := mq.NewConnection(mq.EXECUTION_MSG_QUEUE)
	if err := conn.Connect(); err != nil {
		panic(err)
	}
	defer conn.ChannelClose()

	msgs, err := conn.Consume()
	if err != nil {
		panic(err)
	}

	forever := make(chan bool)

	// infinite consume message from MQ
	go func() {
		for delivery := range msgs {

			lib.DeployPod(delivery.Body)

			delivery.Ack(false)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}
