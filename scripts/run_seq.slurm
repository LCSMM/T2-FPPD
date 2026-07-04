#!/bin/bash
#SBATCH --job-name=t2_seq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --time=16:00:00
#SBATCH --output=resultados/seq_%j.out

set -euo pipefail

N="${MATRIX_N:-5000}"

cd "$SLURM_SUBMIT_DIR/sequencial"
go build -o matmul_seq
./matmul_seq -n "$N"
