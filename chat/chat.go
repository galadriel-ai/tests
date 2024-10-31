package main

import (
	"context"
	"flag"
	"fmt"
	"log"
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

func sendChatCompletion(client *openai.Client, ctx context.Context, model string, prompt string, maxTokens int, wg *sync.WaitGroup, resultChan chan<- RequestResult, semaphore chan struct{}, progressChan chan<- struct{}, debug bool) {
	defer wg.Done()
	defer func() { <-semaphore }() // Release semaphore when done

	start := time.Now()
	var firstTokenTime time.Duration
	completionTokens := 0
	promptTokens := 0

	// Set a timeout for each request to avoid indefinite hanging
	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Create the request for chat completion with streaming enabled
	req := openai.ChatCompletionRequest{
		Model:     model,
		Messages:  []openai.ChatCompletionMessage{{Role: "user", Content: prompt}},
		Stream:    true,
		MaxTokens: maxTokens,
		StreamOptions: &openai.StreamOptions{
			IncludeUsage: true,
		},
	}

	stream, err := client.CreateChatCompletionStream(reqCtx, req)
	if err != nil {
		fmt.Printf("Error: %v", err)
		resultChan <- RequestResult{responseTime: time.Since(start), success: false}
		progressChan <- struct{}{}
		return
	}
	defer stream.Close()

	success := true
	for {
		response, err := stream.Recv()
		if err != nil {
			if err.Error() != "EOF" {
				fmt.Printf("Streaming error: %v", err)
				success = false
			}
			break
		}
		// Streaming error received from server
		if response.ID == "" && response.Object == "" && response.Created == 0 && response.Choices == nil && response.Model == ""{
			fmt.Printf("Streaming error occurred!")
			success = false
		}
		if len(response.Choices) > 0 {
			if firstTokenTime.Nanoseconds() == 0 {
				firstTokenTime = time.Since(start)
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
	resultChan <- RequestResult{responseTime: duration, firstTokenTime: firstTokenTime, completionTokens: completionTokens, promptTokens: promptTokens, success: success}
	progressChan <- struct{}{} // Notify progress even on failure
}

// checkLLM sends a simple request with prompt "hello" to verify the LLM is active
func checkLLM(client *openai.Client, ctx context.Context, model string) error {
	req := openai.ChatCompletionRequest{
		Model:    model,
		Messages: []openai.ChatCompletionMessage{{Role: "user", Content: "hello"}},
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	resp, err := client.CreateChatCompletion(reqCtx, req)
	if err != nil {
		return fmt.Errorf("could not reach LLM server: %v", err)
	}

	// Check if the response has valid content
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content == "" {
		return fmt.Errorf("received invalid response from LLM")
	}
	return nil
}

func printProgressBar(done, total int) {
	percent := (float64(done) / float64(total)) * 100
	barSize := 40 // Number of characters in the progress bar
	doneBars := int((float64(barSize) * percent) / 100)
	fmt.Printf("\rProgress [%-*s] %d%% (%d/%d)", barSize, string(repeat('#', doneBars)), int(percent), done, total)
}

// Helper function to repeat a character for the progress bar
func repeat(char rune, count int) []rune {
	arr := make([]rune, count)
	for i := 0; i < count; i++ {
		arr[i] = char
	}
	return arr
}

func main() {
	// Define command-line flags
	totalRequests := flag.Int("total", 1000, "Total number of requests to send")
	concurrency := flag.Int("concurrent", 100, "Maximum number of concurrent requests")
	datasetFilename := flag.String("dataset", "datasets/im_feeling_curious.jsonl", "Path to the dataset file")
	baseURL := flag.String("base-url", "http://34.78.190.171/v1", "Base URL for the OpenAI API")
	model := flag.String("model", "neuralmagic/Meta-Llama-3.1-8B-Instruct-FP8", "Model to use for chat completion")
	maxTokens := flag.Int("max-tokens", 1000, "Maximum number of tokens to generate")
	debug := flag.Bool("debug", false, "Enables debug print")
	apiKey := flag.String("api-key", "consumer-api-key", "API KEY to be used when calling API")

	// Parse the command-line flags
	flag.Parse()

	dataset_loader, err := NewLoader(*datasetFilename)
	if err != nil {
		fmt.Println("Error loading dataset:", err)
		return
	}
	fmt.Println("Loaded", len(dataset_loader.data), "prompt(s)")

	config := openai.DefaultConfig(*apiKey)
	config.BaseURL = *baseURL

	client := openai.NewClientWithConfig(config)

	// Context to handle request cancellation if needed
	ctx := context.Background()

	// Perform a sanity check to see if the LLM is reachable
	fmt.Print("Performing LLM sanity check... ")
	if err := checkLLM(client, ctx, *model); err != nil {
		log.Fatalf("LLM sanity check failed: %v", err)
	}
	fmt.Println("all good, proceeding with load test.")

	// Wait group to wait for all goroutines
	var wg sync.WaitGroup

	// Create channels for results and progress tracking
	resultChan := make(chan RequestResult, *totalRequests)
	progressChan := make(chan struct{}, *totalRequests)

	// Create a semaphore to limit the number of concurrent goroutines
	semaphore := make(chan struct{}, *concurrency)

	// Start a goroutine for progress tracking
	if !*debug {
		go func() {
			done := 0
			for range progressChan {
				done++
				printProgressBar(done, *totalRequests)
			}
			fmt.Println() // Move to the next line after progress is complete
		}()

	}
	// Start time of the test
	startTime := time.Now()

	// Launch goroutines to send requests
	for i := 0; i < *totalRequests; i++ {
		wg.Add(1)

		// Acquire a slot in the semaphore
		semaphore <- struct{}{}

		// Send the request in a new goroutine
		go sendChatCompletion(client, ctx, *model, dataset_loader.GetRandomPrompt(), *maxTokens, &wg, resultChan, semaphore, progressChan, *debug)
	}

	// Wait for all requests to complete
	wg.Wait()
	close(resultChan)
	close(progressChan)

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

	time.Sleep(1 * time.Second) // Wait for the progress bar to complete
	// Print statistics
	if *debug {
		fmt.Println("")
	}
	fmt.Println("Load Test Completed:")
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
	fmt.Printf("Average Tokens per Second per Request: %.2f\n", averageTokensPerSecond)
}
