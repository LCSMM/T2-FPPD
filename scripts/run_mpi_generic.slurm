#!/bin/bash
#SBATCH --job-name=t2_mpi
#SBATCH --output=resultados/mpi_%j.out

set -euo pipefail

N="${MATRIX_N:-5000}"

cd "$SLURM_SUBMIT_DIR/paralelo"
go mod tidy
go build -o matmul_mpi
mpirun -np "$SLURM_NTASKS" ./matmul_mpi -n "$N"
