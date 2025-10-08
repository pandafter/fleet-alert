package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/gofiber/fiber/v2"

	httpHandler "github.com/tu-org/fleet-alerts/services/api-ingestor/internal/http"
	q "github.com/tu-org/fleet-alerts/services/api-ingestor/internal/queue"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	region := os.Getenv("AWS_REGION")
	eventsQueueURL := os.Getenv("EVENTS_QUEUE_URL")
	if region == "" || eventsQueueURL == "" {
		log.Fatal("missing env AWS_REGION or EVENTS_QUEUE_URL")
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}
	sqsClient := sqs.NewFromConfig(cfg)

	queue := q.NewSQSClient(sqsClient, eventsQueueURL)
	app := fiber.New(fiber.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	})

	// Health endpoint para healthcheck
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	h := httpHandler.NewHandler(queue)
	app.Post("/events", h.PostEvents)

	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8090"
		}
		log.Printf("api-ingestor listening on :%s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	_ = app.Shutdown()
}
