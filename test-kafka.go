package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jredhbot/opencode-tui/internal/kafka"
)

func main() {
	// Create producer
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "opencode-test",
	})
	defer producer.Close()

	// Send test message
	msg := kafka.Message{
		Content:   "Hello from opencode-tui test!",
		Timestamp: time.Now(),
		SessionID: "test-session-123",
		UserID:    "test-user",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fmt.Println("Sending test message to Kafka...")
	if err := producer.Send(ctx, msg); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Println("✅ Message sent successfully!")
	fmt.Println("   Topic: opencode-test")
	fmt.Println("   Content:", msg.Content)
	fmt.Println("   Session:", msg.SessionID)
	fmt.Println("   User:", msg.UserID)
	fmt.Println("\nCheck Kafka UI at http://localhost:8080 to see the message!")
}
