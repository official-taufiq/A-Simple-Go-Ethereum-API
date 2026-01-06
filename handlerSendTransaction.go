package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type TransactionRequest struct {
	RecipientAddress string `json:"recipientaddress"`
	Amount           string `json:"amount"`
	PrivateKey       string `json:"privatekey"`
}

func (cfg Config) handlerSendTransaction(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	// convert hex-encoded private key to ECDSA private key object usable by eth code.
	privateKey, err := crypto.HexToECDSA(req.PrivateKey)
	if err != nil {
		http.Error(w, "Invalid private key", http.StatusBadRequest)
		return
	}
	pubKey := privateKey.Public()

	publicKey, ok := pubKey.(*ecdsa.PublicKey)
	if !ok {
		http.Error(w, "Public key curropted", http.StatusInternalServerError)
		return
	}

	senderAddress := crypto.PubkeyToAddress(*publicKey)

	if !common.IsHexAddress(req.RecipientAddress) {
		http.Error(w, "Invalid recipient address", http.StatusBadRequest)
		return
	}
	recipientAddress := common.HexToAddress(req.RecipientAddress)

	nonce, err := cfg.client.PendingNonceAt(context.Background(), senderAddress)
	if err != nil {
		http.Error(w, "Couldn't fetch Nonce", http.StatusInternalServerError)
		return
	}

	amount, err := EthToWei(req.Amount)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusBadRequest)
	}

	senderBalance, err := cfg.client.BalanceAt(context.Background(), senderAddress, nil)
	if err != nil {
		http.Error(w, "Failed to Check Sender's balance", http.StatusInternalServerError)
		return
	}

	if amount.Cmp(senderBalance) > 0 {
		http.Error(w, "Insufficient Balance", http.StatusBadRequest)
		return
	}

	gasPrice, err := cfg.client.SuggestGasPrice(context.Background())
	if err != nil {
		http.Error(w, "Couldn't fetch gas price", http.StatusInternalServerError)
		return
	}
	msg := ethereum.CallMsg{
		From:     senderAddress,
		To:       &recipientAddress,
		Value:    amount,
		Data:     nil,
		GasPrice: gasPrice,
	}
	gasLimit, err := cfg.client.EstimateGas(context.Background(), msg)
	if err != nil {
		http.Error(w, "failed to estimate gas", http.StatusInternalServerError)
		return
	}

	transaction := types.NewTransaction(nonce, recipientAddress, amount, gasLimit, gasPrice, nil)

	chainId, err := cfg.client.NetworkID(context.Background())
	if err != nil {
		http.Error(w, "Couldn't fetch chainId", http.StatusInternalServerError)
		return
	}

	signedTransaction, err := types.SignTx(transaction, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		http.Error(w, "Couldn't sign transaction", http.StatusInternalServerError)
		return
	}

	if err := cfg.client.SendTransaction(context.Background(), signedTransaction); err != nil {
		http.Error(w, fmt.Sprintf("Failed to send amount:%s to recipient:%s", req.Amount, req.RecipientAddress), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"Status":          "Success",
		"TransactionHash": signedTransaction.Hash().Hex(),
	}); err != nil {
		http.Error(w, "error encoding transaction status", http.StatusInternalServerError)
	}
}
