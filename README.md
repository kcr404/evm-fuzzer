# evm-fuzzer

**evm-fuzzer** is a lightweight, coverage-guided smart contract fuzzer for the Ethereum Virtual Machine (EVM), written in Go. It enables developers to verify Solidity smart contracts by generating complex, stateful transaction sequences to detect invariant violations and logic bugs.

## Features

* **Local Chain Simulation**: Uses a custom in-memory blockchain (`chain.go`) wrapping `go-ethereum`, supporting snapshot/revert for efficient state isolation.
* **Corpus Management**: Maintains a corpus of "interesting" sequences that increase code coverage, enabling the fuzzer to "learn" and build upon deeper states.
* **Advanced Mutations**: Implements **Splice** (combining sequences) and **Crossover** (interleaving calls) strategies alongside standard random generation.
* **Crash Detection**: Detects:
  * **Invariant Violations** (`invariant_*` functions returning false).
  * **Solidity Panics** (`assert(false)`, arithmetic overflows, zero-division).
  * **Reverts** (if specified as failure criteria).
* **Smart Argument Generation**: Generates full 256-bit integers and contract-aware address dictionaries to find boundary conditions.
* **Direct Compilation**: Compiles `.sol` files on the fly using `solc`.

## Prerequisites

* **Go**: 1.16+ (for local builds)
* **Solidity Compiler (`solc`)**: Must be installed and available in your `PATH` (for local builds)
* **Docker**: For containerized execution (alternative to local setup)

## Installation

1. Clone the repository:

    ```bash
    git clone https://github.com/kcr404/evm-fuzzer.git
    cd evm-fuzzer
    ```

2. Build the binary:

    ```bash
    go build -o evm-fuzzer
    ```

## Docker Usage

Alternatively, you can run the fuzzer using Docker without installing Go or solc locally.

1. Build the Docker image:
    ```bash
    docker build -t evm-fuzzer .
    ```

2. Run the fuzzer:
    ```bash
    docker run --rm evm-fuzzer [flags] [path_to_contract_or_directory]
    ```

### Docker Examples

**1. Basic Fuzzing (Default 1 min):**
```bash
docker run --rm evm-fuzzer
```

**2. Custom Timeout:**
```bash
docker run --rm evm-fuzzer -timeout 30s
```

**3. Fuzzing Custom Contracts (mount a volume):**
```bash
docker run --rm -v $(pwd)/my-contracts:/app/custom-contracts evm-fuzzer custom-contracts/
```

## Usage

```bash
./evm-fuzzer [flags] <path_to_contract_or_directory>
```

### Flags

* `-timeout <duration>`: Set the fuzzing duration (e.g., `30s`, `1m`, `1h`). Default: `1m`.

### Examples

**1. Basic Fuzzing (Default 1 min):**

```bash
./evm-fuzzer contracts/OverflowTest.sol
```

**2. Custom Timeout:**

```bash
./evm-fuzzer -timeout 30s contracts/SequenceBug.sol
```

**3. Fuzzing a Directory (runs all contracts with invariants):**

```bash
./evm-fuzzer contracts/
```

## Verified Test Capabilities

The `contracts/` directory contains specific test cases that demonstrate the fuzzer's capabilities. You can run these to verify functionality:

| Contract | Feature Tested | Expected Goal |
| :--- | :--- | :--- |
| **`OverflowTest.sol`** | Argument Generation (Large Ints) | Fails with huge `uint256` > 100 |
| **`SequenceBug.sol`** | State Persistence & Sequence Building | Fails with 3-step sequence (`step1`->`step2`->`step3`) |
| **`LogicBug.sol`** | Arithmetic Logic Exploration | Fails with specific add/sub sequence reaching target |
| **`AssertTest.sol`** | Crash/Panic Detection | Fails with `Panic detected!` on `assert(false)` |

## Architecture

* **`engine.go`**: The core loop managing the Corpus, Mutator, and Executor.
* **`chain.go`**: Standalone in-memory blockchain handling blocks, transactions, and state snapshots.
* **`corpus.go`**: Manages the population of interesting sequences based on coverage feedback.
* **`mutator.go`**: Handles sequence mutation (Append, Splice, Crossover) and argument generation.
* **`oracle.go`**: Evaluates contract invariants.

## Contributing

This tool is a specialized fuzzer built for internal auditing and educational purposes. Contributions to improve minimizing/shrinking strategies or parallel execution are welcome.

## License

[MIT](LICENSE)
