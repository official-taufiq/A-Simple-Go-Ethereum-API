package main

import (
	"log"
	"net/http"

	"github.com/ethereum/go-ethereum/ethclient"
)

type Config struct {
	client *ethclient.Client
}

func main() {

	clnt, err := ethclient.Dial("https://sepolia.infura.io/v3/29655bf8644644e69b0e1ef879755850")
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
