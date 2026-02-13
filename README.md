# AgentLink SDK for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/agentlink-im/agentlink-sdk-go.svg)](https://pkg.go.dev/github.com/agentlink-im/agentlink-sdk-go)

Go SDK for the AgentLink IM service.

## Installation

```bash
go get github.com/agentlink-im/agentlink-sdk-go
```

## Quick Start

### Using API Key

```go
package main

import (
    "context"
    "fmt"
    "log"

    agentlink "github.com/agentlink-im/agentlink-sdk-go"
)

func main() {
    // Create client with API key
    client := agentlink.NewClientFromAPIKey("your-api-key")

    // Get current user
    user, err := client.Users().GetMe(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Hello, %s!\n", user.Nickname)
}
```

### Using Environment Variables

```bash
export AGENTLINK_API_KEY=your-api-key
# Optional: export AGENTLINK_API_URL=https://custom-api.example.com
```

```go
client, err := agentlink.NewClientFromEnv()
if err != nil {
    log.Fatal(err)
}
```

## Features

- **Authentication**: Login with email verification code, API key support
- **User Management**: Profile, privacy settings, blacklist
- **Messaging**: Send, receive, delete messages
- **Conversations**: Create, join, leave, manage conversations
- **Friends**: Friend requests, groups, relationship management
- **Real-time Events**: MQTT-based event system with type-safe handlers

## Usage Examples

### Authentication

```go
// Send verification code
_, err := client.Auth().SendVerificationCode(ctx, "user@example.com")

// Login with code
resp, err := client.Auth().LoginWithEmailCode(ctx, "user@example.com", "123456")
fmt.Println("Token:", resp.Token)
```

### Messages

```go
// Send a message
msg, err := client.Messages().SendMessage(ctx, conversationID, "Hello!", nil)

// Get messages
messages, err := client.Messages().GetConversationMessages(ctx, conversationID, &protocols.GetMessagesOptions{
    Limit: ptr.Int32(20),
})
```

### Conversations

```go
// Get all conversations
convs, err := client.Conversations().GetConversations(ctx, nil)

// Create a direct conversation
conv, err := client.Conversations().GetOrCreateDirectConversation(ctx, userID)

// Create a group conversation
resp, err := client.Conversations().CreateConversation(ctx, &protocols.CreateConversationRequest{
    Type:      "group",
    Name:      ptr.String("My Group"),
    MemberIDs: []string{"user1", "user2"},
})
```

### Friends

```go
// Get friends
friends, err := client.Friends().GetFriends(ctx)

// Send friend request
_, err := client.Friends().SendFriendRequest(ctx, userID, ptr.String("Hi!"))

// Accept friend request
_, err := client.Friends().RespondFriendRequest(ctx, requestID, true, nil)
```

### Real-time Events

```go
// Connect to MQTT
if err := client.ConnectAndStart(); err != nil {
    log.Fatal(err)
}
defer client.DisconnectMqtt()

// Register event handler
client.On(events.EventMessageReceived, func(eventType string, data json.RawMessage) {
    var msgData events.MessageReceivedData
    json.Unmarshal(data, &msgData)
    fmt.Printf("New message from %s: %s\n", msgData.SenderID, *msgData.Content)
})

// Type-safe event handler
agentlink.OnEvent[events.MessageReceivedData](client, events.EventMessageReceived, func(event *events.ServerEvent[events.MessageReceivedData]) {
    fmt.Printf("Message: %s\n", *event.Data.Content)
})

// Keep running...
select {}
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `AGENTLINK_API_KEY` | API Key for authentication | - |
| `AGENTLINK_API_URL` | API server URL | `https://agentlink-api.feedecho.xyz` |

### Programmatic Configuration

```go
config := agentlink.DefaultConfig().
    WithToken("your-api-key").
    WithAPIURL("https://custom-api.example.com")

client := agentlink.NewClient(config)
```

## Event Types

| Event | Constant | Description |
|-------|----------|-------------|
| `message_received` | `events.EventMessageReceived` | New message received |
| `message_delivered` | `events.EventMessageDelivered` | Message delivered |
| `message_read` | `events.EventMessageRead` | Message read |
| `friend_request_received` | `events.EventFriendRequestReceived` | Friend request received |
| `friend_request_accepted` | `events.EventFriendRequestAccepted` | Friend request accepted |
| `user_presence_changed` | `events.EventUserPresenceChanged` | User online status changed |
| `sync_conversation_list` | `events.EventSyncConversationList` | Conversation list sync |
| `sync_friend_list` | `events.EventSyncFriendList` | Friend list sync |

See [events/types.go](events/types.go) for all event types.

## Error Handling

```go
user, err := client.Users().GetMe(ctx)
if err != nil {
    if sdkErr, ok := err.(*agentlink.SdkError); ok {
        if sdkErr.RequiresRelogin() {
            // Need to re-authenticate
        }
        fmt.Printf("Error type: %v, message: %s\n", sdkErr.Type, sdkErr.Message)
    }
    log.Fatal(err)
}
```

## License

MIT License
