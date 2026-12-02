package main

import (
	"encoding/json"
	"log"
	"media-pipeline/model"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	log.Println("[WORKER] Connecting to RabbitMQ at amqp://guest:guest@localhost:5672/...")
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

	if err := ch.Qos(3, 0, false); err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	const workersCount = 3
	log.Printf("[WORKER] Starting Worker Pool with %d concurrent goroutines (QoS Prefetch=3)...", workersCount)

	var wg sync.WaitGroup
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	for i := 1; i <= workersCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range msgs {
				var task model.VideoTask
				if err := json.Unmarshal(msg.Body, &task); err != nil {
					log.Printf("[WORKER-%d] [ERROR] Invalid JSON: %v -> Sending NACK", workerID, err)
					_ = msg.Nack(false, false)
					continue
				}

				log.Printf("[WORKER-%d] Received task ID=%s Filename=%q Res=%q", workerID, task.ID, task.Filename, task.Resolution)
				time.Sleep(1 * time.Second)
				_ = msg.Ack(false)
				log.Printf("[WORKER-%d] [DONE] Task ID=%s processed successfully -> Sending ACK", workerID, task.ID)
			}
		}(i)
	}

	<-stopChan
	log.Println("[WORKER] Shutdown signal received. Stopping consumer...")
	_ = ch.Close()
	wg.Wait()
	log.Println("[WORKER] All workers stopped cleanly.")
}
