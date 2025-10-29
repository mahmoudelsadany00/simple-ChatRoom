package shared

import "time"

// Message represents a chat message
type Message struct {
    Username string
    Content  string
    Time     time.Time
}

// ChatService is the RPC interface for the chat server
type ChatService struct {
    messages []Message
}

// SendMessageRequest represents a request to send a message
type SendMessageRequest struct {
    Username string
    Content  string
}

// SendMessageResponse represents the response after sending a message
type SendMessageResponse struct {
    Success   bool
    Message   string
    MessageCount int
}

// GetHistoryRequest represents a request to get chat history
type GetHistoryRequest struct {
    Username string
}

// GetHistoryResponse represents the chat history response
type GetHistoryResponse struct {
    Success  bool
    Messages []Message
    Message  string
}