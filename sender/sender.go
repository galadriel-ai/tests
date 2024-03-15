package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type SignedTransaction struct {
	RawTransaction string `json:"raw_transaction"`
}

func sendTransaction(txHex string, wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()

	client, err := ethclient.Dial(os.Getenv("RPC_URL"))
	if err != nil {
		fmt.Printf("Failed to connect to the Ethereum client: %v\n", err)
		return
	}
	txBytes, err := hex.DecodeString(txHex[2:])
	if err != nil {
		fmt.Printf("Error decoding transaction hex: %v\n", err)
		return
	}

	tx := new(types.Transaction)
	if err := tx.UnmarshalBinary(txBytes); err != nil {
		fmt.Printf("Error unmarshalling transaction: %v\n", err)
		return
	}

	err = client.SendTransaction(context.Background(), tx)
	if err != nil {
		fmt.Printf("Error sending transaction: %v\n", err)
		return
	}

	results <- tx.Hash().Hex()
}

func main() {
	file, err := os.ReadFile("../data/signed_transactions.json")
	if err != nil {
		fmt.Printf("Error reading signed transactions file: %v\n", err)
		return
	}

	var signedTransactions []SignedTransaction
	if err := json.Unmarshal(file, &signedTransactions); err != nil {
		fmt.Printf("Error unmarshalling signed transactions: %v\n", err)
		return
	}

	var wg sync.WaitGroup
	results := make(chan string, len(signedTransactions))

	for _, tx := range signedTransactions {
		wg.Add(1)
		go sendTransaction(tx.RawTransaction, &wg, results)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var txHashes []string
	for result := range results {
		fmt.Println("Transaction sent with hash:", result)
		txHashes = append(txHashes, result)
	}

	fileData, err := json.MarshalIndent(txHashes, "", "    ")
	if err != nil {
		fmt.Printf("Error marshalling transaction hashes to JSON: %v\n", err)
		return
	}

	err = os.WriteFile("../data/tx_hashes.json", fileData, 0644)
	if err != nil {
		fmt.Printf("Error writing transaction hashes to file: %v\n", err)
		return
	}

}
