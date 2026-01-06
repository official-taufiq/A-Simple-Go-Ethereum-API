package main

import (
	"errors"
	"math/big"
)

func WeiToEther(wei *big.Int) *big.Float {
	weiFloat := new(big.Float).SetInt(wei)
	eth := new(big.Float).Quo(weiFloat, big.NewFloat(1e18))
	return eth
}

func EthToWei(amount string) (*big.Int, error) {
	amountEth, ok := new(big.Rat).SetString(amount)
	if !ok {
		return nil, errors.New("Invalid Amount")
	}

	amountWei := new(big.Rat).Mul(amountEth, big.NewRat(1e18, 1))

	return new(big.Int).Div(amountWei.Num(), amountWei.Denom()), nil
}
