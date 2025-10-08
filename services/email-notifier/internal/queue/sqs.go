package queue

import "github.com/aws/aws-sdk-go-v2/service/sqs"

type Client struct {
	SQS      *sqs.Client
	QueueURL string
}
