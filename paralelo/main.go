package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"

	mpi "github.com/mnlphlp/gompi"
)

const (
	defaultN = 5000
	seed     = int64(42)
)

const (
	tagMeta   = 10
	tagB      = 20
	tagAChunk = 30
	tagResult = 40
)

type mpiCommunicator interface {
	Barrier()
	Send(data interface{}, dest int, tag int) int
	Recv(data interface{}, source int, tag int) int
}

func main() {
	n := flag.Int("n", defaultN, "dimensão das matrizes quadradas")
	flag.Parse()

	mpi.Init()
	defer mpi.Finalize()

	comm := mpi.NewComm(true)
	rank := comm.GetRank()
	size := comm.GetSize()

	if *n <= 0 {
		if rank == 0 {
			fmt.Fprintln(os.Stderr, "erro: n deve ser maior que zero")
		}
		return
	}

	if size > *n {
		if rank == 0 {
			fmt.Fprintf(os.Stderr, "erro: número de processos (%d) não pode ser maior que N (%d)\n", size, *n)
		}
		return
	}

	if rank == 0 {
		runMaster(comm, *n, size)
	} else {
		runWorker(comm, rank)
	}
}

func runMaster(comm mpiCommunicator, n int, size int) {
	fmt.Printf("Multiplicação de matrizes %dx%d (MPI com %d processos)\n", n, n, size)

	// O mestre gera as duas matrizes usando a mesma seed da versão sequencial.
	A, B := generateMatrices(n)
	C := make([]float64, n*n)

	fmt.Println("Matrizes geradas. Iniciando distribuição, cálculo e coleta...")
	comm.Barrier()
	start := time.Now()

	// Modelo mestre-trabalhador com decomposição por linhas:
	// cada processo recebe um bloco de linhas de A e calcula as mesmas linhas em C.
	for worker := 1; worker < size; worker++ {
		startRow, rows := rowsForRank(n, size, worker)
		meta := []int{n, startRow, rows}

		comm.Send(meta, worker, tagMeta)
		comm.Send(B, worker, tagB)
		comm.Send(A[startRow*n:(startRow+rows)*n], worker, tagAChunk)
	}

	// O rank 0 também calcula uma parte do trabalho, em vez de só coordenar.
	startRow, rows := rowsForRank(n, size, 0)
	localC := make([]float64, rows*n)
	multiplyRows(A[startRow*n:(startRow+rows)*n], B, localC, n, rows)
	copy(C[startRow*n:(startRow+rows)*n], localC)

	// Recebe os blocos de C calculados pelos demais processos.
	for worker := 1; worker < size; worker++ {
		var meta []int
		comm.Recv(&meta, worker, tagResult)
		if len(meta) != 2 {
			panic("metadados de resultado inválidos recebidos do processo " + strconv.Itoa(worker))
		}

		workerStartRow := meta[0]
		workerRows := meta[1]
		chunk := make([]float64, workerRows*n)

		comm.Recv(chunk, worker, tagResult)
		copy(C[workerStartRow*n:(workerStartRow+workerRows)*n], chunk)
	}

	elapsed := time.Since(start)
	fmt.Printf("\nTempo total MPI: %v\n", elapsed)
	fmt.Printf("Tempo total MPI segundos: %.6f\n", elapsed.Seconds())

	printVerification(C, n)
}

func runWorker(comm mpiCommunicator, rank int) {
	comm.Barrier()

	var meta []int
	comm.Recv(&meta, 0, tagMeta)
	if len(meta) != 3 {
		panic("metadados inválidos recebidos pelo processo " + strconv.Itoa(rank))
	}

	n := meta[0]
	startRow := meta[1]
	rows := meta[2]

	var B []float64
	var AChunk []float64

	comm.Recv(&B, 0, tagB)
	comm.Recv(&AChunk, 0, tagAChunk)

	CChunk := make([]float64, rows*n)
	multiplyRows(AChunk, B, CChunk, n, rows)

	comm.Send([]int{startRow, rows}, 0, tagResult)
	comm.Send(CChunk, 0, tagResult)
}

func rowsForRank(n int, size int, rank int) (int, int) {
	baseRows := n / size
	extraRows := n % size

	rows := baseRows
	if rank < extraRows {
		rows++
	}

	startRow := rank*baseRows + minInt(rank, extraRows)
	return startRow, rows
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func generateMatrices(n int) ([]float64, []float64) {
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

func multiplyRows(AChunk, B, CChunk []float64, n int, rows int) {
	for localI := 0; localI < rows; localI++ {
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += AChunk[localI*n+k] * B[k*n+j]
			}
			CChunk[localI*n+j] = sum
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
