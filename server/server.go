package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
	"time"

	"chatroom/shared"
)

type ChatServer struct {
    messages []shared.Message
    mutex    sync.RWMutex
}

func (c *ChatServer) SendMessage(req shared.SendMessageRequest, res *shared.SendMessageResponse) error {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    
    message := shared.Message{
        Username: req.Username,
        Content:  req.Content,
        Time:     time.Now(),
    }
    
    c.messages = append(c.messages, message)
    
    res.Success = true
    res.Message = "Message sent successfully"
    res.MessageCount = len(c.messages)
    
    fmt.Printf("%s: %s\n", req.Username, req.Content)
    return nil
}

func (c *ChatServer) GetHistory(req shared.GetHistoryRequest, res *shared.GetHistoryResponse) error {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    res.Success = true
    res.Messages = make([]shared.Message, len(c.messages))
    copy(res.Messages, c.messages)
    res.Message = fmt.Sprintf("Retrieved %d messages", len(c.messages))
    
    return nil
}

func main() {
    chatServer := &ChatServer{
        messages: make([]shared.Message, 0),
    }
    
    rpc.Register(chatServer)
    
    listener, err := net.Listen("tcp", ":8080")
    if err != nil {
        log.Fatal("Error starting server:", err)
    }
    
    fmt.Println("Chat server started on port 8080")
    fmt.Println("Waiting for connections...")
    
    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Printf("Error accepting connection: %v", err)
            continue
        }
        
        go rpc.ServeConn(conn)
    }
}