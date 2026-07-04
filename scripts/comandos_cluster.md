# Comandos para executar no cluster Atlântica

> Rode estes comandos a partir da raiz do projeto, onde aparecem as pastas `sequencial/`, `paralelo/`, `scripts/` e `resultados/`.

## 1. Teste rápido antes do experimento oficial

```bash
# Sequencial pequeno
cd sequencial
go build -o matmul_seq
./matmul_seq -n 200
cd ..

# Paralelo pequeno
cd paralelo
go mod tidy
go build -o matmul_mpi
mpirun -np 4 ./matmul_mpi -n 200
cd ..
```

Compare os valores de verificação. Eles precisam ser iguais entre sequencial e paralelo para o mesmo N.

## 2. Baseline sequencial oficial

Executar pelo menos 3 vezes e anotar a mediana:

```bash
sbatch scripts/run_seq.slurm
sbatch scripts/run_seq.slurm
sbatch scripts/run_seq.slurm
```

## 3. Experimentos MPI sugeridos

O cluster permite no máximo 2 jobs na fila por usuário. Então envie dois, espere terminar, depois envie os próximos.

### Escalabilidade intra-nó

```bash
sbatch --nodes=1 --ntasks=1  --time=16:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=1 --ntasks=2  --time=16:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=1 --ntasks=4  --time=16:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=1 --ntasks=8  --time=16:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=1 --ntasks=16 --time=16:00:00 scripts/run_mpi_generic.slurm
```

### Comparação intra-nó vs inter-nós

```bash
sbatch --nodes=2 --ntasks=8  --time=08:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=2 --ntasks=16 --time=08:00:00 scripts/run_mpi_generic.slurm
sbatch --nodes=4 --ntasks=16 --time=04:00:00 scripts/run_mpi_generic.slurm
```

## 4. Se N=5000 ficar pesado demais

Use temporariamente um N menor para depurar:

```bash
MATRIX_N=1000 sbatch --nodes=1 --ntasks=4 --time=01:00:00 scripts/run_mpi_generic.slurm
```

Para o relatório, registre claramente o N final usado. O valor sugerido no enunciado é N=5000.

## 5. Como pegar os tempos

Depois que os jobs terminarem:

```bash
grep -R "Tempo total" resultados/*.out
```

Copie o campo `Tempo total segundos` para `resultados/tempos.csv`.
