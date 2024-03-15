package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	file, err := os.ReadFile("../data/tx_hashes.json")
	if err != nil {
		log.Fatalf("Error reading tx_hashes.json: %v", err)
	}

	var txHashes []string
	if err := json.Unmarshal(file, &txHashes); err != nil {
		log.Fatalf("Error unmarshalling JSON data: %v", err)
	}

	fmt.Println("Fetching transaction statuses...")
	succeededCount, failedCount := fetchTransactionStatus(txHashes)

	fmt.Printf("Total transactions: %d. Succeeded: %d. Failed: %d.\n", len(txHashes), succeededCount, failedCount)
}

func fetchTransactionStatus(txHashes []string) (int, int) {
	var wg sync.WaitGroup
	statusChannel := make(chan string, len(txHashes))

	for _, txHash := range txHashes {
		wg.Add(1)
		go func(txHash string) {
			defer wg.Done()
			client, err := ethclient.Dial(os.Getenv("RPC_URL"))
			if err != nil {
				log.Fatalf("Failed to connect to the Ethereum client: %v", err)
			}
			receipt, err := client.TransactionReceipt(context.Background(), common.HexToHash(txHash))
			if err != nil || receipt.Status == 0 {
				statusChannel <- "failed"
			} else {
				statusChannel <- "succeeded"
			}
		}(txHash)
	}

	go func() {
		wg.Wait()
		close(statusChannel)
	}()

	succeededCount, failedCount := 0, 0
	for status := range statusChannel {
		if status == "succeeded" {
			succeededCount++
		} else {
			failedCount++
		}
	}

	return succeededCount, failedCount
}
