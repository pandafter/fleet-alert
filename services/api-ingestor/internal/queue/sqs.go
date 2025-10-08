package queue

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type SQSClient struct {
	client   *sqs.Client
	queueURL string
}

func NewSQSClient(c *sqs.Client, url string) *SQSClient {
	return &SQSClient{client: c, queueURL: url}
}

func (q *SQSClient) Publish(ctx context.Context, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	var dedup, group string
	var mp map[string]any
	if err := json.Unmarshal(b, &mp); err == nil {
		if v, ok := mp["id"].(string); ok {
			dedup = v
		}
		if p, ok := mp["payload"].(map[string]any); ok {
			if v, ok := p["vehicleId"].(string); ok {
				group = v
			}
		}
	}

	_, err = q.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:               &q.queueURL,
		MessageBody:            awsString(string(b)),
		MessageGroupId:         awsString(group), // FIFO
		MessageDeduplicationId: awsString(dedup), // FIFO
		MessageAttributes: map[string]types.MessageAttributeValue{
			"contentType": {DataType: awsString("String"), StringValue: awsString("application/json")},
		},
	})
	return err
}

func awsString(s string) *string { return &s }
