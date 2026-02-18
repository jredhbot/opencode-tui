# OpenCode TUI

A beautiful terminal UI chat interface with Kafka message streaming. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and designed to be embeddable in other Go applications.

## Features

- **Rich text editing** with cursor visibility and keyboard navigation
- **Word-based navigation** (Ctrl+Left/Right to jump words)
- **Multi-line support** with auto-expanding textarea
- **Kafka integration** with JSON message metadata
- **Reusable library** for embedding in other Go projects
- **Docker Compose** setup for quick Kafka environment

## Quick Start

### 1. Start Kafka

```bash
docker-compose up -d
```

This starts:
- **Kafka** on `localhost:9092` (~180 MB memory)
- **Zookeeper** on `localhost:2181` (~67 MB memory)
- **Total**: ~247 MB (memory-optimized for local development)

**Optional: Start Kafka UI** (adds ~130 MB):
```bash
docker-compose --profile ui up -d
```
This adds a web interface on `http://localhost:8080` for debugging

### 2. Run the TUI

```bash
go run cmd/opencode-tui/main.go
```

Or with custom configuration:

```bash
go run cmd/opencode-tui/main.go \
  --brokers localhost:9092 \
  --topic my-chat \
  --user alice \
  --session abc123
```

### 3. Start typing!

- **Type** to compose your message
- **Enter** to send to Kafka
- **Alt+Enter** to insert a new line
- **Ctrl+Left/Right** to jump between words
- **Arrow keys** for cursor navigation
- **Ctrl+C** to quit

## Message Format

Messages sent to Kafka are JSON objects with metadata:

```json
{
  "content": "Hello, world!",
  "timestamp": "2025-02-17T10:30:00Z",
  "session_id": "abc123-def456",
  "user_id": "alice"
}
```

## Using as a Library

The TUI can be embedded in your own Go applications:

```go
package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jredhbot/opencode-tui/internal/kafka"
	"github.com/jredhbot/opencode-tui/internal/tui"
)

func main() {
	// Create Kafka producer
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "my-topic",
	})
	defer producer.Close()

	// Create TUI model
	model := tui.New(tui.Config{
		SessionID:     "my-session",
		UserID:        "my-user",
		Sender:        producer,
		InitialHeight: 3,
		MaxHeight:     20,
		Placeholder:   "Type something...",
	})

	// Run TUI
	p := tea.NewProgram(model)
	p.Run()
}
```

## Integration with `ctl`

This library is designed to be imported by the `ctl` tool for agent-to-agent communication:

### Example: Add to `ctl`

1. **Add dependency** to `ctl/go.mod`:
   ```bash
   cd ctl/
   go get github.com/jredhbot/opencode-tui
   ```

2. **Create command** in `ctl/cmd/chat.go`:
   ```go
   package cmd
   
   import (
   	tea "github.com/charmbracelet/bubbletea"
   	"github.com/jredhbot/opencode-tui/internal/kafka"
   	"github.com/jredhbot/opencode-tui/internal/tui"
   	"github.com/spf13/cobra"
   )
   
   var chatCmd = &cobra.Command{
   	Use:   "chat",
   	Short: "Launch interactive chat interface",
   	Run: func(cmd *cobra.Command, args []string) {
   		brokers, _ := cmd.Flags().GetString("brokers")
   		topic, _ := cmd.Flags().GetString("topic")
   		
   		producer := kafka.NewProducer(kafka.ProducerConfig{
   			Brokers: []string{brokers},
   			Topic:   topic,
   		})
   		defer producer.Close()
   		
   		model := tui.New(tui.Config{
   			Sender: producer,
   		})
   		
   		p := tea.NewProgram(model)
   		p.Run()
   	},
   }
   
   func init() {
   	rootCmd.AddCommand(chatCmd)
   	chatCmd.Flags().String("brokers", "localhost:9092", "Kafka brokers")
   	chatCmd.Flags().String("topic", "ctl-chat", "Kafka topic")
   }
   ```

3. **Usage**:
   ```bash
   ctl chat
   ctl chat --topic agent-communication --brokers kafka.prod:9092
   ```

### Use Cases for `ctl` Integration

- **Agent collaboration**: Agents communicate via Kafka-backed chat
- **Task coordination**: Send task updates to a shared topic
- **Logging**: Stream structured logs to Kafka for centralized analysis
- **Event streaming**: Publish events during workstream execution

## Architecture

```
opencode-tui/
├── cmd/
│   └── opencode-tui/       # Standalone CLI application
│       └── main.go
├── internal/
│   ├── kafka/              # Kafka producer/consumer (reusable)
│   │   └── producer.go
│   └── tui/                # Bubble Tea TUI model (reusable)
│       └── model.go
├── docker-compose.yml      # Kafka + Zookeeper setup
├── go.mod
└── README.md
```

### Design Philosophy

- **`internal/tui`**: Pure TUI logic, no Kafka coupling (accepts `MessageSender` interface)
- **`internal/kafka`**: Kafka client abstraction
- **`cmd/opencode-tui`**: Wires everything together for standalone use
- **Interfaces**: `MessageSender` interface allows testing and alternate backends

## Development

### Install dependencies

```bash
go mod tidy
```

### Build

```bash
go build -o bin/opencode-tui cmd/opencode-tui/main.go
```

### Run

```bash
./bin/opencode-tui
```

### Test (coming soon)

```bash
go test ./...
```

## Configuration

### Environment Variables

```bash
export KAFKA_BROKERS="localhost:9092"
export KAFKA_TOPIC="opencode-chat"
export USER_ID="alice"
```

### Command-line Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--brokers` | `localhost:9092` | Comma-separated Kafka broker addresses |
| `--topic` | `opencode-chat` | Kafka topic to send messages to |
| `--user` | _(empty)_ | User ID for message metadata |
| `--session` | _(auto-generated)_ | Session ID for message grouping |

## License

AGPL-3.0

## Contributing

Pull requests welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Roadmap

- [ ] Add consumer to display incoming messages in real-time
- [ ] Support multiple Kafka topics (tab switching)
- [ ] Message history with scrollback
- [ ] Syntax highlighting for code snippets
- [ ] File attachment support
- [ ] End-to-end encryption option
- [ ] Integration with Discord/Slack webhooks
