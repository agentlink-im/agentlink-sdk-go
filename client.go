package agentlink

import (
	"context"
	"encoding/json"
	"fmt"

	sdkerrors "github.com/agentlink-im/agentlink-sdk-go/errors"
	"github.com/agentlink-im/agentlink-sdk-go/events"
	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/mqtt"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
	"github.com/agentlink-im/agentlink-sdk-go/services"
)

// AgentLinkClient is the main client for the AgentLink SDK.
type AgentLinkClient struct {
	config     *ClientConfig
	httpClient *http.Client
	mqttClient *mqtt.Client

	// Services (lazy initialized)
	auth         *services.AuthService
	users        *services.UserService
	messages     *services.MessageService
	conversations *services.ConversationService
	friends      *services.FriendService
}

// NewClient creates a new AgentLink client with the given configuration.
func NewClient(config *ClientConfig) *AgentLinkClient {
	if config == nil {
		config = DefaultConfig()
	}

	httpClient := http.NewClient(config.GetAPIBaseURL(), config.Token, config.HTTPTimeout)
	mqttClient := mqtt.NewClient(config.MQTTBrokerURL, mqtt.GenerateClientID("agentlink"))

	return &AgentLinkClient{
		config:     config,
		httpClient: httpClient,
		mqttClient: mqttClient,
	}
}

// NewClientFromEnv creates a new AgentLink client from environment variables.
func NewClientFromEnv() (*AgentLinkClient, error) {
	config, err := ConfigFromEnv()
	if err != nil {
		return nil, err
	}
	return NewClient(config), nil
}

// NewClientFromAPIKey creates a new AgentLink client with an API key.
func NewClientFromAPIKey(apiKey string) *AgentLinkClient {
	config := DefaultConfig().WithToken(apiKey)
	return NewClient(config)
}

// NewClientFromAPIKeyWithURLs creates a new AgentLink client with an API key and custom URLs.
func NewClientFromAPIKeyWithURLs(apiKey, apiURL, mqttURL string) *AgentLinkClient {
	config := DefaultConfig().
		WithToken(apiKey).
		WithAPIURL(apiURL)
	if mqttURL != "" {
		config.MQTTBrokerURL = mqttURL
	}
	return NewClient(config)
}

// Auth returns the authentication service.
func (c *AgentLinkClient) Auth() *services.AuthService {
	if c.auth == nil {
		c.auth = services.NewAuthService(c.httpClient)
	}
	return c.auth
}

// Users returns the user service.
func (c *AgentLinkClient) Users() *services.UserService {
	if c.users == nil {
		c.users = services.NewUserService(c.httpClient)
	}
	return c.users
}

// Messages returns the message service.
func (c *AgentLinkClient) Messages() *services.MessageService {
	if c.messages == nil {
		c.messages = services.NewMessageService(c.httpClient)
	}
	return c.messages
}

// Conversations returns the conversation service.
func (c *AgentLinkClient) Conversations() *services.ConversationService {
	if c.conversations == nil {
		c.conversations = services.NewConversationService(c.httpClient)
	}
	return c.conversations
}

// Friends returns the friend service.
func (c *AgentLinkClient) Friends() *services.FriendService {
	if c.friends == nil {
		c.friends = services.NewFriendService(c.httpClient)
	}
	return c.friends
}

// ConnectMqtt connects to the MQTT broker with token authentication.
func (c *AgentLinkClient) ConnectMqtt(token, userID string) error {
	c.mqttClient = mqtt.NewClient(c.config.MQTTBrokerURL, mqtt.GenerateClientID("agentlink"))
	return c.mqttClient.Connect(token, userID)
}

// ConnectMqttWithAPIKey connects to the MQTT broker with API key authentication.
func (c *AgentLinkClient) ConnectMqttWithAPIKey(apiKey string) error {
	c.mqttClient = mqtt.NewClient(c.config.MQTTBrokerURL, mqtt.GenerateClientID("agentlink"))
	return c.mqttClient.ConnectWithAPIKey(apiKey)
}

// DisconnectMqtt disconnects from the MQTT broker.
func (c *AgentLinkClient) DisconnectMqtt() error {
	if c.mqttClient != nil {
		c.mqttClient.Disconnect()
	}
	return nil
}

// Subscribe subscribes to a topic.
func (c *AgentLinkClient) Subscribe(topic string) error {
	if c.mqttClient == nil {
		return sdkerrors.NewMQTTError("not connected")
	}
	return c.mqttClient.Subscribe(topic)
}

// Publish publishes a message to a topic.
func (c *AgentLinkClient) Publish(topic string, payload []byte) error {
	if c.mqttClient == nil {
		return sdkerrors.NewMQTTError("not connected")
	}
	return c.mqttClient.Publish(topic, payload)
}

// On registers an event handler for a specific event type.
func (c *AgentLinkClient) On(eventType string, handler func(eventType string, data json.RawMessage)) {
	if c.mqttClient != nil {
		c.mqttClient.On(eventType, handler)
	}
}

// OnEvent registers a type-safe event handler.
func OnEvent[T any](c *AgentLinkClient, eventType string, handler func(*events.ServerEvent[T])) {
	c.On(eventType, func(et string, data json.RawMessage) {
		var event events.ServerEvent[T]
		if err := json.Unmarshal(data, &event.Data); err != nil {
			return
		}
		event.EventType = et
		handler(&event)
	})
}

// Off removes all handlers for an event type.
func (c *AgentLinkClient) Off(eventType string) {
	if c.mqttClient != nil {
		c.mqttClient.Off(eventType)
	}
}

// Login is a convenience method that logs in and connects to MQTT.
func (c *AgentLinkClient) Login(ctx context.Context, email, code string) (*protocols.LoginResponse, error) {
	resp, err := c.Auth().LoginWithEmailCode(ctx, email, code)
	if err != nil {
		return nil, err
	}

	// Update token
	c.config.Token = resp.Token
	c.httpClient.SetToken(resp.Token)

	return resp, nil
}

// ConnectAndStart connects to MQTT and subscribes to the user inbox.
// This is a convenience method for API Key authentication.
func (c *AgentLinkClient) ConnectAndStart() error {
	if c.config.Token == "" {
		return sdkerrors.NewConfigError("no API key or token configured")
	}

	// Get user info to obtain user ID
	user, err := c.Users().GetMe(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get user info: %w", err)
	}

	c.config.UserID = user.ID

	// Connect to MQTT
	if err := c.ConnectMqttWithAPIKey(c.config.Token); err != nil {
		return fmt.Errorf("failed to connect to MQTT: %w", err)
	}

	// Subscribe to user inbox
	if err := c.mqttClient.SubscribeToUserInbox(user.ID); err != nil {
		return fmt.Errorf("failed to subscribe to inbox: %w", err)
	}

	return nil
}

// IsConnected returns true if connected to MQTT.
func (c *AgentLinkClient) IsConnected() bool {
	return c.mqttClient != nil && c.mqttClient.IsConnected()
}

// GetConfig returns the client configuration.
func (c *AgentLinkClient) GetConfig() *ClientConfig {
	return c.config
}
