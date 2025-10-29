package main

import (
    "bufio"
    "fmt"
    "log"
    "net/rpc"
    "os"
    "os/signal"
    "strings"
    "syscall"
    "time"
    
    "chatroom/shared"
)

func main() {
    fmt.Print("Enter your username: ")
    reader := bufio.NewReader(os.Stdin)
    username, err := reader.ReadString('\n')
    if err != nil {
        log.Fatal("Error reading username:", err)
    }
    username = strings.TrimSpace(username)
    
    client, err := rpc.Dial("tcp", "localhost:8080")
    if err != nil {
        log.Fatal("Error connecting to server:", err)
    }
    defer client.Close()
    
    fmt.Printf("Connected to chat server as %s\n", username)
    fmt.Println("Type your messages (type 'exit' to quit):")
    fmt.Println("------------------------------------------")
    
    setupCloseHandler(client, username)
    
    for {
        fmt.Print("> ")
        message, err := reader.ReadString('\n')
        if err != nil {
            log.Printf("Error reading input: %v", err)
            continue
        }
        
        message = strings.TrimSpace(message)
        
        if strings.ToLower(message) == "exit" {
            fmt.Println("Goodbye!")
            break
        }
        
        if message == "" {
            continue
        }
        
        req := shared.SendMessageRequest{
            Username: username,
            Content:  message,
        }
        var res shared.SendMessageResponse
        
        err = client.Call("ChatServer.SendMessage", req, &res)
        if err != nil {
            log.Printf("Error sending message: %v", err)
            fmt.Println("Server might be down. Trying to reconnect...")
            
            client, err = reconnect()
            if err != nil {
                log.Fatal("Failed to reconnect to server:", err)
            }
            fmt.Println("Reconnected to server!")
            continue
        }
        
        if res.Success {
            fmt.Printf("✓ Message sent (%d total messages)\n", res.MessageCount)
        } else {
            fmt.Printf("✗ Failed to send message: %s\n", res.Message)
        }
        
        displayChatHistory(client)
    }
}

func displayChatHistory(client *rpc.Client) {
    var historyRes shared.GetHistoryResponse
    err := client.Call("ChatServer.GetHistory", shared.GetHistoryRequest{}, &historyRes)
    if err != nil {
        log.Printf("Error fetching chat history: %v", err)
        return
    }
    
    if historyRes.Success && len(historyRes.Messages) > 0 {
        fmt.Println("\n--- Chat History ---")
        for _, msg := range historyRes.Messages {
            fmt.Printf("[%s] %s: %s\n", 
                msg.Time.Format("15:04:05"), 
                msg.Username, 
                msg.Content)
        }
        fmt.Println("--------------------\n")
    }
}

func reconnect() (*rpc.Client, error) {
    maxRetries := 5
    for i := 0; i < maxRetries; i++ {
        client, err := rpc.Dial("tcp", "localhost:8080")
        if err == nil {
            return client, nil
        }
        
        fmt.Printf("Reconnection attempt %d/%d failed. Retrying in 2 seconds...\n", i+1, maxRetries)
        time.Sleep(2 * time.Second)
    }
    
    return nil, fmt.Errorf("failed to reconnect after %d attempts", maxRetries)
}

func setupCloseHandler(client *rpc.Client, username string) {
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    
    go func() {
        <-c
        fmt.Println("\n\nInterrupt received, closing connection...")
        if client != nil {
            client.Close()
        }
        fmt.Println("Goodbye!", username)
        os.Exit(0)
    }()
}