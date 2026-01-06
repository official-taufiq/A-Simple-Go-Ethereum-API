package main

import (
	"context"
	"encoding/json"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
	"net/http"
)

func main() {

	clnt, err := ethclient.Dial("https://mainnet.infura.io/v3/29655bf8644644e69b0e1ef879755850")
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

	mux.HandleFunc("GET /balance/{address}", config.getBalanceHandler)

	log.Printf("Starting Server on port%s", port)
	log.Fatal(srv.ListenAndServe())
}

type BalanceResponse struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
}

type Config struct {
	client *ethclient.Client
}

func (cfg Config) getBalanceHandler(w http.ResponseWriter, r *http.Request) {
	address := r.PathValue("address")
	if !common.IsHexAddress(address) {
		http.Error(w, "Invalid Ethereum address", http.StatusBadRequest)
		return
	}
	account := common.HexToAddress(address)
	balance, err := cfg.client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		http.Error(w, "Failed to fethc balance", http.StatusInternalServerError)
	}
	balanceEth := WeiToEther(balance)
	res := BalanceResponse{
		Address: address,
		Balance: balanceEth.String(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func WeiToEther(wei *big.Int) *big.Float {
	weiFloat := new(big.Float).SetInt(wei)
	eth := new(big.Float).Quo(weiFloat, big.NewFloat(1e18))
	return eth
}
