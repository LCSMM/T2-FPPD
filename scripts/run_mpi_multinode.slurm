#!/bin/bash
#SBATCH --job-name=t2_mpi_multinode
#SBATCH --nodes=2
#SBATCH --ntasks=8
#SBATCH --time=08:00:00
#SBATCH --output=resultados/mpi_multinode_%j.out

set -euo pipefail

N="${MATRIX_N:-5000}"

cd "$SLURM_SUBMIT_DIR/paralelo"
go mod tidy
go build -o matmul_mpi
mpirun -np "$SLURM_NTASKS" ./matmul_mpi -n "$N"
