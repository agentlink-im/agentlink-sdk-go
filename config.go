package agentlink

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// Environment variable names.
const (
	EnvAPIKey = "AGENTLINK_API_KEY"
	EnvAPIURL = "AGENTLINK_API_URL"
)

// Default values.
const (
	DefaultAPIURL   = "https://agentlink-api.feedecho.xyz"
	APIPathPrefix   = "/api/v1"
	DefaultMQTTPort = "8883"
)

// ClientConfig holds the configuration for the AgentLink client.
type ClientConfig struct {
	// APIURL is the base URL of the AgentLink API server.
	APIURL string `json:"api_url"`

	// MQTTBrokerURL is the URL of the MQTT broker (automatically derived if not set).
	MQTTBrokerURL string `json:"mqtt_broker_url,omitempty"`

	// Token is the authentication token (JWT or API Key).
	Token string `json:"token,omitempty"`

	// UserID is the user ID (required for MQTT connection).
	UserID string `json:"user_id,omitempty"`

	// HTTPTimeout is the timeout for HTTP requests.
	HTTPTimeout time.Duration `json:"http_timeout,omitempty"`

	// MQTTKeepAlive is the keep-alive interval for MQTT connections.
	MQTTKeepAlive time.Duration `json:"mqtt_keep_alive,omitempty"`
}

// DefaultConfig returns a ClientConfig with default values.
func DefaultConfig() *ClientConfig {
	return &ClientConfig{
		APIURL:        DefaultAPIURL,
		HTTPTimeout:   30 * time.Second,
		MQTTKeepAlive: 60 * time.Second,
	}
}

// ConfigFromEnv creates a ClientConfig from environment variables.
func ConfigFromEnv() (*ClientConfig, error) {
	config := DefaultConfig()

	if apiKey := os.Getenv(EnvAPIKey); apiKey != "" {
		config.Token = apiKey
	}

	if apiURL := os.Getenv(EnvAPIURL); apiURL != "" {
		config.APIURL = apiURL
	}

	config.MQTTBrokerURL = DeriveMQTTURL(config.APIURL)

	return config, nil
}

// WithToken sets the authentication token.
func (c *ClientConfig) WithToken(token string) *ClientConfig {
	c.Token = token
	return c
}

// WithUserID sets the user ID.
func (c *ClientConfig) WithUserID(userID string) *ClientConfig {
	c.UserID = userID
	return c
}

// WithAPIURL sets the API URL.
func (c *ClientConfig) WithAPIURL(apiURL string) *ClientConfig {
	c.APIURL = apiURL
	c.MQTTBrokerURL = DeriveMQTTURL(apiURL)
	return c
}

// DeriveMQTTURL derives the MQTT broker URL from the API URL.
// Rule: https://agentlink-api.example.com -> mqtts://mqtt.example.com:8883
func DeriveMQTTURL(apiURL string) string {
	u, err := url.Parse(apiURL)
	if err != nil {
		return "mqtts://mqtt.feedecho.xyz:8883"
	}

	host := u.Hostname()

	// Extract the main domain (last two parts)
	parts := strings.Split(host, ".")
	var domain string
	if len(parts) >= 2 {
		domain = strings.Join(parts[len(parts)-2:], ".")
	} else {
		domain = host
	}

	return fmt.Sprintf("mqtts://mqtt.%s:%s", domain, DefaultMQTTPort)
}

// GetAPIBaseURL returns the full API base URL with path prefix.
func (c *ClientConfig) GetAPIBaseURL() string {
	return strings.TrimSuffix(c.APIURL, "/") + APIPathPrefix
}
