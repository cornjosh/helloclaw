// Package cli provides the CLI channel implementation.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/cornjosh/helloclaw/internal/channel"
	"github.com/cornjosh/helloclaw/internal/version"
)

// Channel implements a CLI-based message channel.
type Channel struct {
	name    string
	handler channel.MessageHandler
	reader  *bufio.Reader
	running bool
	mu      sync.RWMutex
}

// NewChannel creates a new CLI channel.
func NewChannel() *Channel {
	return &Channel{
		name:   "cli",
		reader: bufio.NewReader(os.Stdin),
	}
}

// Name returns the channel name.
func (c *Channel) Name() string {
	return c.name
}

// Start starts the CLI channel.
func (c *Channel) Start(ctx context.Context) error {
	c.mu.Lock()
	c.running = true
	c.mu.Unlock()

	// Print welcome message
	c.printWelcome()

	return nil
}

// Stop stops the CLI channel.
func (c *Channel) Stop(ctx context.Context) error {
	c.mu.Lock()
	c.running = false
	c.mu.Unlock()

	fmt.Println("\nGoodbye!")
	return nil
}

// SetHandler sets the message handler.
func (c *Channel) SetHandler(handler channel.MessageHandler) {
	c.handler = handler
}

// Run starts the main input loop.
func (c *Channel) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Read input
			input, err := c.readLine()
			if err != nil {
				return err
			}

			// Skip empty input
			if strings.TrimSpace(input) == "" {
				continue
			}

			// Handle special commands
			if handled := c.handleCommand(ctx, input); handled {
				continue
			}

			// Create message
			msg := &channel.Message{
				Content:   input,
				ChannelID: c.name,
			}

			// Call handler
			if c.handler != nil {
				response, err := c.handler(ctx, msg)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					continue
				}

				// Print response
				if response != nil {
					fmt.Println(response.Content)
				}
			}
		}
	}
}

// readLine reads a line from stdin.
func (c *Channel) readLine() (string, error) {
	fmt.Print("You: ")
	input, err := c.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

// handleCommand handles special CLI commands.
func (c *Channel) handleCommand(ctx context.Context, input string) bool {
	lowerInput := strings.ToLower(input)

	switch {
	case lowerInput == "exit" || lowerInput == "quit":
		c.Stop(ctx)
		os.Exit(0)
		return true

	case lowerInput == "help":
		c.printHelp()
		return true

	case lowerInput == "version":
		fmt.Println(version.FullName())
		return true

	case strings.HasPrefix(lowerInput, "/"):
		// Handle slash commands (to be extended)
		c.handleSlashCommand(ctx, input)
		return true
	}

	return false
}

// handleSlashCommand handles slash commands.
func (c *Channel) handleSlashCommand(ctx context.Context, input string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return
	}

	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "/help":
		c.printHelp()
	case "/reset":
		// This will be handled by the handler
		if c.handler != nil {
			msg := &channel.Message{
				Content:   "/reset",
				ChannelID: c.name,
				Metadata:  map[string]any{"command": "reset"},
			}
			response, _ := c.handler(ctx, msg)
			if response != nil {
				fmt.Println(response.Content)
			}
		}
	case "/history":
		if c.handler != nil {
			msg := &channel.Message{
				Content:   "/history",
				ChannelID: c.name,
				Metadata:  map[string]any{"command": "history"},
			}
			response, _ := c.handler(ctx, msg)
			if response != nil {
				fmt.Println(response.Content)
			}
		}
	case "/clear":
		// Clear screen
		fmt.Print("\033[H\033[2J")
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		fmt.Println("Type 'help' for available commands")
	}
}

// printWelcome prints the welcome message.
func (c *Channel) printWelcome() {
	fmt.Printf("%s\n", version.FullName())
	fmt.Println("Type 'exit' or 'quit' to exit.")
	fmt.Println("Type 'help' for available commands.")
	fmt.Println()
}

// printHelp prints the help message.
func (c *Channel) printHelp() {
	fmt.Println(`
Available commands:
  exit, quit  - Exit the program
  help        - Show this help message
  version     - Show version information
  /reset      - Reset the conversation
  /history    - Show conversation history
  /clear      - Clear the screen

Just type your message to interact with the assistant.`)
}

// IsRunning returns whether the channel is running.
func (c *Channel) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running
}
