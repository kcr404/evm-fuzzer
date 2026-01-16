# evm-fuzzer

**evm-fuzzer** is a lightweight, coverage-guided smart contract fuzzer for the Ethereum Virtual Machine (EVM), written in Go. Inspired by Echidna, it allows developers to test Solidity smart contracts by generating random transaction sequences and verifying invariants.

## Features

*   **Local Chain Simulation**: Runs on a custom, in-memory blockchain implementation (`chain.go`) that mimics the behavior of a real Ethereum node.
*   **Invariant Fuzzing**: Checks user-defined invariants (view functions returning `bool`) after every transaction sequence.
*   **Coverage Tracking**: Tracks program counter (PC) coverage to guide the fuzzer (basic implementation).
*   **State Reset**: Automatically reverts blockchain state to a clean snapshot between fuzzing runs for isolation.
*   **Direct Compilation**: Compiles `.sol` files on the fly using `solc`.

## Prerequisites

*   **Go**: 1.16+ (Project uses `go-ethereum` v1.16 components)
*   **Solidity Compiler (`solc`)**: Must be installed and available in your `PATH`.

## Installation

1.  Clone the repository:
    ```bash
    git clone https://github.com/your-repo/evm-fuzzer.git
    cd evm-fuzzer
    ```
2.  Build the binary:
    ```bash
    go build -o evm-fuzzer
    ```

## Usage

Run the fuzzer by specifying a target Solidity file or a directory containing contracts:

```bash
./evm-fuzzer <path_to_contract_or_directory>
```

### Example:

To fuzz the example `BuggyVault` contract:

```bash
./evm-fuzzer contracts/BuggyVault.sol
```

The fuzzer will:
1.  Compile the contract.
2.  Deploy it to the simplified local chain.
3.  Generate random transaction sequences (calling `deposit`, `withdraw`, etc.).
4.  Check the `echidna_balance_invariant()` (or similar boolean properties).
5.  Report any failures and print the sequence that caused them.

## Architecture

*   **`chain.go`**: A standalone, in-memory blockchain that wraps `go-ethereum`'s `vm`, `state`, and `core` packages. It handles block creation, transaction execution, and state management (Snapshot/Revert).
*   **`evm.go`**: The executor that connects the fuzzer loop to the chain. It manages the lifecycle of a fuzzing sequence.
*   **`oracle.go`**: Checks contract invariants (functions starting with `echidna_` or `invariant_`) to determine pass/fail status.
*   **`mutator.go`**: Generates and mutates input data for transactions.

## Contributing

This is an experimental tool built for educational and internal testing purposes. Contributions are welcome!

## License

[MIT](LICENSE)
