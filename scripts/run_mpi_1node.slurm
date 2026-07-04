#!/bin/bash
#SBATCH --job-name=t2_mpi_1node
#SBATCH --nodes=1
#SBATCH --ntasks=4
#SBATCH --time=16:00:00
#SBATCH --output=resultados/mpi_1node_%j.out

set -euo pipefail

N="${MATRIX_N:-5000}"

cd "$SLURM_SUBMIT_DIR/paralelo"
go mod tidy
go build -o matmul_mpi
mpirun -np "$SLURM_NTASKS" ./matmul_mpi -n "$N"
