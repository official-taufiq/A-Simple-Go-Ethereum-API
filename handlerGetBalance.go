package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/common"
)

type Balance struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
}

func (cfg Config) handlerGetBalance(w http.ResponseWriter, r *http.Request) {
	address := r.PathValue("address")
	if !common.IsHexAddress(address) {
		http.Error(w, "Invalid Ethereum address", http.StatusBadRequest)
		return
	}
	account := common.HexToAddress(address)
	balance, err := cfg.client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		http.Error(w, "Failed to fetch balance", http.StatusInternalServerError)
		return
	}
	balanceEth := WeiToEther(balance)
	res := Balance{
		Address: address,
		Balance: balanceEth.String(),
	}
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	encoder.Encode(&res)
}
