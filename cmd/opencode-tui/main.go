package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jredhbot/opencode-tui/internal/kafka"
	"github.com/jredhbot/opencode-tui/internal/tui"
)

func main() {
	// Flags
	brokers := flag.String("brokers", "localhost:9092", "Kafka broker addresses (comma-separated)")
	topic := flag.String("topic", "opencode-chat", "Kafka topic to send messages to")
	userID := flag.String("user", "", "User ID (optional)")
	sessionID := flag.String("session", "", "Session ID (auto-generated if not provided)")
	flag.Parse()

	// Parse brokers
	brokerList := strings.Split(*brokers, ",")
	for i := range brokerList {
		brokerList[i] = strings.TrimSpace(brokerList[i])
	}

	// Create Kafka producer
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: brokerList,
		Topic:   *topic,
	})
	defer producer.Close()

	// Create TUI model
	model := tui.New(tui.Config{
		SessionID:     *sessionID,
		UserID:        *userID,
		Sender:        producer,
		InitialHeight: 3,
		MaxHeight:     20,
	})

	// Run TUI
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Thanks for chatting!")
	os.Exit(0)
}
