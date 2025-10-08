package queue

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type Client struct {
	SQS      *sqs.Client
	QueueURL string
}

func (c *Client) Receive(ctx context.Context, max int32, waitSeconds int32, visibility int32) (*sqs.ReceiveMessageOutput, error) {
	return c.SQS.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            &c.QueueURL,
		MaxNumberOfMessages: max,
		WaitTimeSeconds:     waitSeconds,
		VisibilityTimeout:   visibility,
	})
}

func (c *Client) Delete(ctx context.Context, receiptHandle *string) error {
	_, err := c.SQS.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      &c.QueueURL,
		ReceiptHandle: receiptHandle,
	})
	return err
}
