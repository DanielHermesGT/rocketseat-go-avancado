package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type Exchange struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func (e *Exchange) enxchage(uV float64, uC string) (float64, error) {
	val, ok := e.Rates[uC]

	if !ok {
		return 0, errors.New("Moeda digitada não existe!")
	}

	return uV * val, nil

}

func main() {
	path := filepath.Join("./", "exchange.json")
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var exchange Exchange
	if err := json.Unmarshal(dat, &exchange); err != nil {
		panic(err)
	}

	uValue := os.Args[1]
	uValueF, _ := strconv.ParseFloat(uValue, 64)
	uCurrency := os.Args[2]

	if len(os.Args) < 3 {
		fmt.Println("Erro: Digite o valor e a moeda desejada")
		return
	}

	res, err := exchange.enxchage(uValueF, uCurrency)

	if err != nil {
		panic(err)
	}

	fmt.Printf("%.2f", res)

}
