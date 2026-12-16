package main

import (
	"log"
	"os"

	mq "workload-pipeline-mng/components/core/common/utils-api/rabbit-mq"
	handler "workload-pipeline-mng/components/core/imagePusher/src/handler"
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")
}

func main() {

	// set mq channel
	envVar := os.Getenv("REPOSITORY_NO")
	Q_ChannelName := mq.VALIDATE_IMAGE_MSG_QUEUE + envVar

	// connect to MQ
	conn := mq.NewConnection(Q_ChannelName)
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

			handler.ImagePushService(delivery.Body, envVar)

			delivery.Ack(false)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}
