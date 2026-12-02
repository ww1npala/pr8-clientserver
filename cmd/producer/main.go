package main

import (
	"context"
	"encoding/json"
	"log"
	"media-pipeline/model"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("video_tasks", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	samples := []struct {
		filename   string
		resolution string
	}{
		{"keynote.mp4", "1080p"},
		{"intro.mov", "720p"},
		{"demo_clip.mp4", "480p"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, s := range samples {
		task := model.VideoTask{
			ID:         uuid.NewString(),
			Filename:   s.filename,
			Resolution: s.resolution,
			CreatedAt:  time.Now(),
		}

		body, err := json.Marshal(task)
		if err != nil {
			log.Fatalf("Failed to marshal task: %v", err)
		}

		err = ch.PublishWithContext(
			ctx,
			"",
			q.Name,
			false,
			false,
			amqp.Publishing{
				DeliveryMode: amqp.Persistent,
				ContentType:  "application/json; charset=utf-8",
				Body:         body,
			},
		)
		if err != nil {
			log.Fatalf("Failed to publish task: %v", err)
		}

		log.Printf("[PRODUCER] Published task ID=%s Filename=%q Resolution=%q", task.ID, task.Filename, task.Resolution)
	}
}
