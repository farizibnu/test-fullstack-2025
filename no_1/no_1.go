package main

import (
	"fmt"
	"math/big"
)

func factorial(n int64) *big.Int {
	if n == 0 {
		return big.NewInt(1)
	}
	result := big.NewInt(1)
	for i := int64(2); i <= n; i++ {
		result.Mul(result, big.NewInt(i))
	}
	return result
}

func factorialDividedByPowerOfTwo(n int64) *big.Int {
	fact := factorial(n)
	powerOfTwo := big.NewInt(1)
	powerOfTwo.Lsh(powerOfTwo, uint(n))
	result := new(big.Int).Div(fact, powerOfTwo)
	if new(big.Int).Mod(fact, powerOfTwo).Cmp(big.NewInt(0)) != 0 {
		result.Add(result, big.NewInt(1))
	}
	return result
}

func main() {
	var n int64
	fmt.Print("Masukkan bilangan bulat n: ")
	fmt.Scan(&n)
	if n < 0 {
		fmt.Println("n harus bilangan bulat non-negatif")
		return
	}
	result := factorialDividedByPowerOfTwo(n)
	fmt.Printf("Hasil faktorial %d dibagi 2 pangkat %d (pembulatan ke atas) adalah: %s\n", n, n, result.String())
}
