package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

const CompletionTokens = 121
const TokensPerSecond = 70

type ChatCompletionRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Stream bool `json:"stream"`
}

type ChatCompletionChunk struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
}

type ChatCompletionChoice struct {
	Delta        ChatCompletionMessageDelta `json:"delta,omitempty"`
	Message      ChatCompletionMessage      `json:"message,omitempty"`
	Index        int                        `json:"index"`
	FinishReason string                     `json:"finish_reason,omitempty"`
}

type ChatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionMessageDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func main() {
	http.HandleFunc("/v1/chat/completions", chatCompletionHandler)
	log.Println("Server is running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func chatCompletionHandler(w http.ResponseWriter, r *http.Request) {
	var req ChatCompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	promptTokens := 0
	for _, message := range req.Messages {
		promptTokens += len(message.Content) / 3
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return
	}

	streamResponse(w, flusher, promptTokens, CompletionTokens)
}

func streamResponse(w io.Writer, flusher http.Flusher, promptTokens int, completionTokens int) {
	responseText := strings.Repeat("This is a simulated response!!", (completionTokens / 10))
	tokens := tokenize(responseText)
	totalTokens := promptTokens + completionTokens

	TokensPerSecond := 70
	delay := time.Second / time.Duration(TokensPerSecond)

	completionID := fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())

	initialChunk := ChatCompletionChunk{
		ID:      completionID,
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   "neuralmagic/Meta-Llama-3.1-8B-Instruct-FP8",
		Choices: []ChatCompletionChoice{
			{
				Delta: ChatCompletionMessageDelta{
					Role: "assistant",
				},
				Index: 0,
			},
		},
	}

	data, _ := json.Marshal(initialChunk)
	fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()

	for _, token := range tokens {
		chunk := ChatCompletionChunk{
			ID:      completionID,
			Object:  "chat.completion.chunk",
			Created: time.Now().Unix(),
			Model:   "neuralmagic/Meta-Llama-3.1-8B-Instruct-FP8",
			Choices: []ChatCompletionChoice{
				{
					Delta: ChatCompletionMessageDelta{
						Content: token,
					},
					Index: 0,
				},
			},
		}

		data, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()

		time.Sleep(delay)
	}

	finalChunk := ChatCompletionChunk{
		ID:      completionID,
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   "neuralmagic/Meta-Llama-3.1-8B-Instruct-FP8",
		Choices: []ChatCompletionChoice{
			{
				Delta:        ChatCompletionMessageDelta{},
				Index:        0,
				FinishReason: "stop",
			},
		},
	}

	data, _ = json.Marshal(finalChunk)
	fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()

	usage := ChatCompletionUsage{
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		TotalTokens:      totalTokens,
	}

	finalResponse := struct {
		ID      string                 `json:"id"`
		Object  string                 `json:"object"`
		Created int64                  `json:"created"`
		Model   string                 `json:"model"`
		Choices []ChatCompletionChoice `json:"choices"`
		Usage   ChatCompletionUsage    `json:"usage"`
	}{
		ID:      completionID,
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   "neuralmagic/Meta-Llama-3.1-8B-Instruct-FP8",
		Choices: []ChatCompletionChoice{},
		Usage:   usage,
	}

	data, _ = json.Marshal(finalResponse)
	fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()
	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()
}

func tokenize(s string) []string {
	runes := []rune(s)
	var chunks []string
	for i := 0; i < len(runes); i += 3 {
		end := i + 3
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[i:end]))
	}
	return chunks
}
