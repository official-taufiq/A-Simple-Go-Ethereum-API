package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
)

type Config struct {
	client *ethclient.Client
}

func main() {
	keyUrl := os.Getenv("NODE_API_URL")
	clnt, err := ethclient.Dial(keyUrl)

	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer clnt.Close()
	log.Println("Connected to Ethereum node!!")

	mux := http.NewServeMux()
	port := ":8000"

	srv := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	config := Config{
		client: clnt,
	}

	mux.HandleFunc("GET /getbalance/{address}", config.handlerGetBalance)
	mux.HandleFunc("POST /send", config.handlerSendTransaction)

	log.Printf("Starting Server on port%s", port)
	log.Fatal(srv.ListenAndServe())
}
