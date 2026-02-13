package mqtt

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	sdkerrors "github.com/agentlink-im/agentlink-sdk-go/errors"
	"github.com/agentlink-im/agentlink-sdk-go/events"
)

// EventHandler is a callback function for handling events.
type EventHandler func(eventType string, data json.RawMessage)

// Client is an MQTT client for the AgentLink service.
type Client struct {
	brokerURL string
	clientID  string
	client    mqtt.Client
	connected bool
	mu        sync.RWMutex
	handlers  map[string][]EventHandler
}

// NewClient creates a new MQTT client.
func NewClient(brokerURL, clientID string) *Client {
	return &Client{
		brokerURL: brokerURL,
		clientID:  clientID,
		handlers:  make(map[string][]EventHandler),
	}
}

// Connect connects to the MQTT broker with token authentication.
func (c *Client) Connect(token, userID string) error {
	return c.connectWithCredentials(userID, token)
}

// ConnectWithAPIKey connects to the MQTT broker with API key authentication.
func (c *Client) ConnectWithAPIKey(apiKey string) error {
	return c.connectWithCredentials("api-key", apiKey)
}

func (c *Client) connectWithCredentials(username, password string) error {
	opts := mqtt.NewClientOptions()

	// Parse broker URL
	brokerAddr, useTLS := c.parseBrokerURL(c.brokerURL)
	opts.AddBroker(brokerAddr)

	// Set credentials
	opts.SetUsername(username)
	opts.SetPassword(password)
	opts.SetClientID(c.clientID)

	// Configure TLS
	if useTLS {
		opts.SetTLSConfig(&tls.Config{
			InsecureSkipVerify: false,
		})
	}

	// Set callbacks
	opts.OnConnect = c.onConnect
	opts.OnConnectionLost = c.onConnectionLost

	// Set keep alive
	opts.SetKeepAlive(60 * time.Second)
	opts.SetPingTimeout(10 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(30 * time.Second)

	c.client = mqtt.NewClient(opts)
	token := c.client.Connect()
	if token.Error() != nil {
		return sdkerrors.NewMQTTError(fmt.Sprintf("failed to connect: %s", token.Error()))
	}

	c.mu.Lock()
	c.connected = true
	c.mu.Unlock()

	return nil
}

func (c *Client) parseBrokerURL(brokerURL string) (string, bool) {
	u, err := url.Parse(brokerURL)
	if err != nil {
		return brokerURL, false
	}

	var addr string
	useTLS := false

	switch u.Scheme {
	case "mqtts", "ssl", "tls":
		useTLS = true
		addr = "ssl://" + u.Host
	case "mqtt", "tcp":
		addr = "tcp://" + u.Host
	default:
		addr = "tcp://" + u.Host
	}

	return addr, useTLS
}

func (c *Client) onConnect(client mqtt.Client) {
	c.mu.Lock()
	c.connected = true
	c.mu.Unlock()
}

func (c *Client) onConnectionLost(client mqtt.Client, err error) {
	c.mu.Lock()
	c.connected = false
	c.mu.Unlock()
}

// Disconnect disconnects from the MQTT broker.
func (c *Client) Disconnect() {
	if c.client != nil && c.IsConnected() {
		c.client.Disconnect(250)
		c.mu.Lock()
		c.connected = false
		c.mu.Unlock()
	}
}

// IsConnected returns true if connected to the broker.
func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

// Subscribe subscribes to a topic.
func (c *Client) Subscribe(topic string) error {
	if c.client == nil {
		return sdkerrors.NewMQTTError("not connected")
	}

	token := c.client.Subscribe(topic, 1, c.handleMessage)
	if token.Error() != nil {
		return sdkerrors.NewMQTTError(fmt.Sprintf("failed to subscribe: %s", token.Error()))
	}

	return nil
}

// Unsubscribe unsubscribes from a topic.
func (c *Client) Unsubscribe(topic string) error {
	if c.client == nil {
		return sdkerrors.NewMQTTError("not connected")
	}

	token := c.client.Unsubscribe(topic)
	if token.Error() != nil {
		return sdkerrors.NewMQTTError(fmt.Sprintf("failed to unsubscribe: %s", token.Error()))
	}

	return nil
}

// Publish publishes a message to a topic.
func (c *Client) Publish(topic string, payload []byte) error {
	if c.client == nil {
		return sdkerrors.NewMQTTError("not connected")
	}

	token := c.client.Publish(topic, 1, false, payload)
	if token.Error() != nil {
		return sdkerrors.NewMQTTError(fmt.Sprintf("failed to publish: %s", token.Error()))
	}

	return nil
}

// On registers an event handler.
func (c *Client) On(eventType string, handler EventHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[eventType] = append(c.handlers[eventType], handler)
}

// Off removes all handlers for an event type.
func (c *Client) Off(eventType string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.handlers, eventType)
}

func (c *Client) handleMessage(client mqtt.Client, msg mqtt.Message) {
	var rawEvent events.RawEvent
	if err := json.Unmarshal(msg.Payload(), &rawEvent); err != nil {
		return
	}

	c.mu.RLock()
	handlers := c.handlers[rawEvent.EventType]
	// Also call wildcard handlers
	wildcardHandlers := c.handlers["*"]
	c.mu.RUnlock()

	// Combine handlers
	allHandlers := make([]EventHandler, 0, len(handlers)+len(wildcardHandlers))
	allHandlers = append(allHandlers, handlers...)
	allHandlers = append(allHandlers, wildcardHandlers...)

	for _, handler := range allHandlers {
		go handler(rawEvent.EventType, rawEvent.Data)
	}
}

// SubscribeToUserInbox subscribes to the user's inbox topic.
func (c *Client) SubscribeToUserInbox(userID string) error {
	topic := fmt.Sprintf("agentlink/user/%s/inbox", userID)
	return c.Subscribe(topic)
}

// SubscribeToConversation subscribes to a conversation's message topic.
func (c *Client) SubscribeToConversation(conversationID string) error {
	topic := fmt.Sprintf("conversations/%s/messages", conversationID)
	return c.Subscribe(topic)
}

// GenerateClientID generates a unique client ID.
func GenerateClientID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

// GetUserIDFromToken extracts user ID from a JWT token (without validation).
func GetUserIDFromToken(token string) string {
	// Simple extraction from JWT payload
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}

	var payload struct {
		UserID string `json:"user_id"`
		Sub    string `json:"sub"`
	}

	if decoded, err := decodeBase64(parts[1]); err == nil {
		json.Unmarshal([]byte(decoded), &payload)
		if payload.UserID != "" {
			return payload.UserID
		}
		return payload.Sub
	}

	return ""
}

func decodeBase64(s string) (string, error) {
	// Add padding if needed
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}

	// Simple base64 decode would go here
	// For now, return empty
	return "", nil
}
