package mq

import "os"

var (
	// Read environment variables injected as secrets
	MQ_USER = os.Getenv("MQ_USER")
	MQ_PW   = os.Getenv("MQ_PW")
	MQ_IP   = os.Getenv("MQ_IP")
	MQ_PORT = os.Getenv("MQ_PORT")

	AMQP_URI = "amqp://" + MQ_USER + ":" + MQ_PW + "@" + MQ_IP + ":" + MQ_PORT + "/"
)
