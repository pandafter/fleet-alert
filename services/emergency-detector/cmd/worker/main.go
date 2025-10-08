package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"

	mylog "github.com/tu-org/fleet-alerts/services/emergency-detector/internal/log"
)

type EventMessage struct {
	ID         string                 `json:"id"`
	ReceivedAt string                 `json:"receivedAt"`
	Payload    struct {
		VehicleID string                 `json:"vehicleId"`
		Timestamp time.Time              `json:"timestamp"`
		Type      string                 `json:"type"`
		Lat       float64                `json:"lat"`
		Lng       float64                `json:"lng"`
		Status    map[string]interface{} `json:"status"`
	} `json:"payload"`
}

func awsString(s string) *string { return &s }

func main() {
	ctx := context.Background()
	region := os.Getenv("AWS_REGION")
	eventsURL := os.Getenv("EVENTS_QUEUE_URL")
	alertsURL := os.Getenv("ALERTS_QUEUE_URL")
	if region == "" || eventsURL == "" || alertsURL == "" {
		log.Fatal("missing env: AWS_REGION/EVENTS_QUEUE_URL/ALERTS_QUEUE_URL")
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatal(err)
	}
	client := sqs.NewFromConfig(cfg)

	for {
		out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            &eventsURL,
			MaxNumberOfMessages: 5,   // Reducido para procesamiento más rápido
			WaitTimeSeconds:     1,   // Polling más frecuente
			VisibilityTimeout:   15,  // Timeout más corto
		})
		if err != nil {
			mylog.Error("emergency-detector", "RECEIVE_ERROR", err, map[string]any{})
			continue
		}
		for _, m := range out.Messages {
			var ev EventMessage
			if err := json.Unmarshal([]byte(*m.Body), &ev); err != nil {
				_, _ = client.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: &eventsURL, ReceiptHandle: m.ReceiptHandle})
				continue
			}

			if ev.Payload.Type == "Emergency" {
				mylog.Info("emergency-detector", "EMERGENCY_RECEIVED", map[string]any{
					"vehicleId":  ev.Payload.VehicleID,
					"eventAt":    ev.Payload.Timestamp.Format(time.RFC3339Nano),
					"receivedAt": time.Now().UTC().Format(time.RFC3339Nano),
					"traceId":    ev.ID,
				})

				body, _ := json.Marshal(map[string]any{
					"id":         ev.ID,
					"vehicleId":  ev.Payload.VehicleID,
					"eventAt":    ev.Payload.Timestamp.Format(time.RFC3339Nano),
					"detectedAt": time.Now().UTC().Format(time.RFC3339Nano),
					"reason":     "type=Emergency",
					"lat":        ev.Payload.Lat,
					"lng":        ev.Payload.Lng,
					"status":     ev.Payload.Status,
				})
				_, err := client.SendMessage(ctx, &sqs.SendMessageInput{
					QueueUrl:               &alertsURL,
					MessageBody:            awsString(string(body)),
					MessageGroupId:         awsString(ev.Payload.VehicleID),
					MessageDeduplicationId: awsString(ev.ID),
					MessageAttributes: map[string]types.MessageAttributeValue{
						"contentType": {DataType: awsString("String"), StringValue: awsString("application/json")},
					},
				})
				if err != nil {
					mylog.Error("emergency-detector", "PUBLISH_ALERT_ERROR", err, map[string]any{"traceId": ev.ID})
				}
			}
			_, _ = client.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: &eventsURL, ReceiptHandle: m.ReceiptHandle})
		}
	}
}
