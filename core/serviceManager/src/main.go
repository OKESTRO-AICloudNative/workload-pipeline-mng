package main

import (
	"log"
	"os"

	mq "workload-pipeline-mng/components/core/common/utils-api/rabbit-mq"
	handler "workload-pipeline-mng/components/core/serviceManager/src/service_manager"
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")
}

func main() {

	// connect to MQ
	conn := mq.NewConnection(mq.SERVICE_MANAGE_QUEUE)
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

			handler.ManageService(delivery.Body)

			delivery.Ack(false)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}
