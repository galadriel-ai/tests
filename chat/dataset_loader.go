package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Chat struct {
	Messages []ChatMessage `json:"chat"`
}

type Loader struct {
	data []Chat
}

func NewLoader(filePath string) (*Loader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not open dataset file: %v", err)
	}
	defer file.Close()

	var dataset []Chat
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		var chat Chat
		line := scanner.Text()

		if err := json.Unmarshal([]byte(line), &chat); err != nil {
			return nil, fmt.Errorf("error decoding JSONL line: %v", err)
		}

		dataset = append(dataset, chat)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading dataset file: %v", err)
	}

	return &Loader{data: dataset}, nil
}

func (loader *Loader) GetRandomPrompt() string {
	randomIndex := rand.Intn(len(loader.data))
	return loader.data[randomIndex].Messages[0].Content
}
