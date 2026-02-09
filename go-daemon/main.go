package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hugolgst/rich-go/client"
)

type Activity struct {
	Filename  string `json:"filename"`
	Filetype  string `json:"filetype"`
	Workspace string `json:"workspace"`
	LineCount int    `json:"line_count"`
	Mode      string `json:"mode"`
	GitRepo   string `json:"git_repo"`
}

type RPCMessage struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type Config struct {
	ClientID     string
	LargeImage   string
	LargeText    string
	lastActivity *Activity
}

var config = &Config{
	ClientID:   "1470448966679134495",
	LargeImage: "neovim",
	LargeText:  "Neovim",
}

func main() {
	logFile, err := os.OpenFile("/tmp/nvim-discord-rpc.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}

	log.Println("Starting nvim-discord-rpc daemon...")

	err = client.Login(config.ClientID)
	if err != nil {
		log.Printf("Failed to connect to Discord: %v\n", err)
		os.Exit(1)
	}
	defer client.Logout()

	log.Println("Connected to Discord RPC")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		log.Printf("Received: %s\n", line)

		var msg RPCMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			log.Printf("Failed to parse JSON: %v\n", err)
			continue
		}

		switch msg.Method {
		case "update":
			handleUpdate(msg.Params)
		case "clear":
			handleClear()
		case "ping":
			sendResponse("pong")
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner error: %v\n", err)
	}
}

func handleUpdate(params json.RawMessage) {
	var activity Activity
	if err := json.Unmarshal(params, &activity); err != nil {
		log.Printf("Failed to parse activity: %v\n", err)
		return
	}

	if config.lastActivity != nil &&
		activity.Filename == config.lastActivity.Filename &&
		activity.Mode == config.lastActivity.Mode {
		return
	}

	config.lastActivity = &activity

	state := fmt.Sprintf("Editing %s", activity.Filename)
	details := fmt.Sprintf("%s • %d lines", activity.Filetype, activity.LineCount)

	if activity.Workspace != "" {
		details = fmt.Sprintf("%s • %s", activity.Workspace, details)
	}

	smallImage := "normal"
	smallText := "Normal Mode"

	switch activity.Mode {
	case "insert":
		smallImage = "insert"
		smallText = "Insert Mode"
	case "visual":
		smallImage = "visual"
		smallText = "Visual Mode"
	case "command":
		smallImage = "command"
		smallText = "Command Mode"
	}

	now := time.Now()
	err := client.SetActivity(client.Activity{
		State:      state,
		Details:    details,
		LargeImage: config.LargeImage,
		LargeText:  config.LargeText,
		SmallImage: smallImage,
		SmallText:  smallText,
		Timestamps: &client.Timestamps{
			Start: &now,
		},
	})

	if err != nil {
		log.Printf("Failed to set activity: %v\n", err)
	} else {
		log.Printf("✓ Updated: %s | %s\n", state, details)
	}

	sendResponse("ok")
}

func handleClear() {
	client.Logout()
	log.Println("Cleared Discord presence")
	sendResponse("ok")
}

func sendResponse(msg string) {
	response := map[string]string{"status": msg}
	data, _ := json.Marshal(response)
	fmt.Println(string(data))
}
