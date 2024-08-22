package main

import (
	"context"
	"flag"
	"fmt"
	"sync"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

type RequestResult struct {
	responseTime     time.Duration
	firstTokenTime   time.Duration
	promptTokens     int
	completionTokens int
	success          bool
}

func sendChatCompletion(client *openai.Client, ctx context.Context, prompt string, wg *sync.WaitGroup, resultChan chan<- RequestResult, semaphore chan struct{}, debug bool) {
	defer wg.Done()
	defer func() { <-semaphore }() // Release semaphore when done

	start := time.Now()
	var firstToken time.Time
	completionTokens := 0
	promptTokens := 0

	// Create the request for chat completion with streaming enabled
	req := openai.ChatCompletionRequest{
		Model:    "hugging-quants/Meta-Llama-3.1-8B-Instruct-AWQ-INT4",
		Messages: []openai.ChatCompletionMessage{{Role: "user", Content: prompt}},
		Stream:   true,
		StreamOptions: &openai.StreamOptions{
			IncludeUsage: true,
		},
	}

	stream, err := client.CreateChatCompletionStream(ctx, req)
	if err != nil {
		fmt.Println("Error:", err)
		resultChan <- RequestResult{responseTime: time.Since(start), success: false}
		return
	}
	defer stream.Close()

	success := true
	for {
		response, err := stream.Recv()
		if err != nil {
			if err.Error() != "EOF" {
				fmt.Println("Streaming error:", err)
				success = false
			}
			break
		}
		if len(response.Choices) > 0 {
			if firstToken.IsZero() {
				firstToken = time.Now()
			}
			if debug {
				fmt.Print(response.Choices[0].Delta.Content)
			}
		} else if response.Usage != nil {
			completionTokens = response.Usage.CompletionTokens
			promptTokens = response.Usage.PromptTokens
		}
	}

	// Record the time taken for this request
	duration := time.Since(start)
	firstTokenTime := firstToken.Sub(start)
	resultChan <- RequestResult{responseTime: duration, firstTokenTime: firstTokenTime, completionTokens: completionTokens, promptTokens: promptTokens, success: success}
}

func main() {
	// Define command-line flags
	totalRequests := flag.Int("total", 1000, "Total number of requests to send")
	concurrency := flag.Int("concurrent", 100, "Maximum number of concurrent requests")
	prompt := flag.String("prompt", "Hello, how are you?", "Prompt to send to the OpenAI chat completions API")
	baseURL := flag.String("base-url", "http://213.180.0.80:47909/v1", "Base URL for the OpenAI API")
	debug := flag.Bool("debug", false, "Enables debug print")

	/*
			HOST = "213.180.0.80"
		PORT = "47909"
	*/
	// Parse the command-line flags
	flag.Parse()

	config := openai.DefaultConfig("dummy")
	config.BaseURL = *baseURL

	client := openai.NewClientWithConfig(config)

	// Context to handle request cancellation if needed
	ctx := context.Background()

	// Wait group to wait for all goroutines
	var wg sync.WaitGroup

	// Create a channel to collect the results
	resultChan := make(chan RequestResult, *totalRequests)

	// Create a semaphore to limit the number of concurrent goroutines
	semaphore := make(chan struct{}, *concurrency)

	// Start time of the test
	startTime := time.Now()

	// Launch goroutines to send requests
	for i := 0; i < *totalRequests; i++ {
		wg.Add(1)

		// Acquire a slot in the semaphore
		semaphore <- struct{}{}

		// Send the request in a new goroutine
		go sendChatCompletion(client, ctx, *prompt, &wg, resultChan, semaphore, *debug)
	}

	// Wait for all requests to complete
	wg.Wait()
	close(resultChan)

	// End time of the test
	endTime := time.Now()

	// Gather statistics
	var successCount, failureCount int
	var totalResponseTime time.Duration
	var completionTokens int
	var promptTokens int
	var totalFirstTokenTime time.Duration

	for result := range resultChan {
		if result.success {
			successCount++
		} else {
			failureCount++
		}
		totalResponseTime += result.responseTime
		totalFirstTokenTime += result.firstTokenTime
		completionTokens += result.completionTokens
		promptTokens += result.promptTokens
	}

	// Total tokens used
	totalTokens := completionTokens + promptTokens

	// Calculate average response time
	averageResponseTime := totalResponseTime / time.Duration(*totalRequests)

	// Calculate total duration of the test
	totalDuration := endTime.Sub(startTime)

	// Calculate tokens per second
	tokensPerSecond := float64(totalTokens) / totalDuration.Seconds()

	// Calculate average tokens per second
	averageTokensPerSecond := float64(totalTokens) / totalResponseTime.Seconds()

	// Print statistics
	fmt.Printf("Load Test Completed:\n")
	fmt.Printf("Total Requests: %d\n", *totalRequests)
	fmt.Printf("Successful Requests: %d\n", successCount)
	fmt.Printf("Failed Requests: %d\n", failureCount)
	fmt.Printf("Total Duration: %v\n", endTime.Sub(startTime))
	fmt.Printf("Average Response Time: %v\n", averageResponseTime)
	fmt.Printf("Completion Tokens: %d\n", completionTokens)
	fmt.Printf("Average Completion Tokens per Request: %d\n", completionTokens/(*totalRequests))
	fmt.Printf("Prompt Tokens: %d\n", promptTokens)
	fmt.Printf("Average Prompt Tokens per Request: %d\n", promptTokens/(*totalRequests))
	fmt.Printf("Average Time to First Token: %v\n", totalFirstTokenTime/time.Duration(*totalRequests))
	fmt.Printf("Total Tokens: %d\n", totalTokens)
	fmt.Printf("Tokens per Second: %.2f\n", tokensPerSecond)
	fmt.Printf("Average Tokens per Second: %.2f\n", averageTokensPerSecond)
}
