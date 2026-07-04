package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"
)

const (
	defaultN = 5000
	seed     = int64(42)
)

func main() {
	n := flag.Int("n", defaultN, "dimensão das matrizes quadradas")
	flag.Parse()

	if *n <= 0 {
		fmt.Fprintln(os.Stderr, "erro: n deve ser maior que zero")
		os.Exit(1)
	}

	fmt.Printf("Multiplicação de matrizes %dx%d (sequencial)\n", *n, *n)

	// A geração das matrizes fica fora da medição, conforme pedido no trabalho.
	A, B := generateMatrices(*n)
	C := make([]float64, (*n)*(*n))

	fmt.Println("Matrizes geradas. Iniciando multiplicação...")
	start := time.Now()

	multiply(A, B, C, *n)

	elapsed := time.Since(start)
	fmt.Printf("\nTempo total: %v\n", elapsed)
	fmt.Printf("Tempo total segundos: %.6f\n", elapsed.Seconds())

	printVerification(C, *n)
}

func generateMatrices(n int) ([]float64, []float64) {
	// Seed fixa para que a versão sequencial e a paralela gerem os mesmos dados.
	rng := rand.New(rand.NewSource(seed))

	A := make([]float64, n*n)
	B := make([]float64, n*n)

	for i := range A {
		A[i] = rng.Float64()
	}
	for i := range B {
		B[i] = rng.Float64()
	}

	return A, B
}

func multiply(A, B, C []float64, n int) {
	// Matrizes armazenadas em slice unidimensional no formato row-major.
	// A[i*n+j] equivale a A[i][j].
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += A[i*n+k] * B[k*n+j]
			}
			C[i*n+j] = sum
		}
	}
}

func checksum(C []float64) float64 {
	total := 0.0
	for _, v := range C {
		total += v
	}
	return total
}

func printVerification(C []float64, n int) {
	fmt.Printf("\nVerificação (valores nos cantos da matriz C):\n")
	fmt.Printf("  C[0][0]       = %.15f\n", C[0])
	fmt.Printf("  C[0][N-1]     = %.15f\n", C[n-1])
	fmt.Printf("  C[N-1][0]     = %.15f\n", C[(n-1)*n])
	fmt.Printf("  C[N-1][N-1]   = %.15f\n", C[(n-1)*n+(n-1)])
	fmt.Printf("  Checksum(C)   = %.15f\n", checksum(C))
}
