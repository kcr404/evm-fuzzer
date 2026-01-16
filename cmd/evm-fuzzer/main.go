package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"

	"evm-fuzzer/internal/compiler"
	"evm-fuzzer/internal/fuzzer"
)

func main() {
	timeout := flag.Duration("timeout", 1*time.Minute, "Fuzzing duration (e.g. 30s, 1m, 1h)")
	flag.Parse()

	targetPath := "contracts"
	if flag.NArg() > 0 {
		targetPath = flag.Arg(0)
	}

	// 1. Compile
	fmt.Printf("Compiling contracts in %s...\n", targetPath)
	contracts, err := compiler.Compile(targetPath)
	if err != nil {
		log.Fatalf("Compilation failed: %v", err)
	}

	var targets []*compiler.Contract
	for _, c := range contracts {
		if len(c.Invariants) > 0 {
			targets = append(targets, c)
		}
	}

	if len(targets) == 0 {
		log.Fatalf("No contract with invariants found!")
	}

	for _, target := range targets {
		fmt.Printf("\n=== Fuzzing Target: %s (Invariants: %d) ===\n", target.Name, len(target.Invariants))

		// 2. Setup EVM
		// Use deployment bytecode (Bin) which includes constructor
		// BinRuntime would skip constructor execution
		deploymentBytecode := common.Hex2Bytes(target.Bin)
		executor, err := fuzzer.NewEVMExecutor(deploymentBytecode)
		if err != nil {
			log.Printf("Failed to initialize EVM for %s: %v", target.Name, err)
			continue
		}

		// 3. Setup Mutator
		var methods []abi.Method
		for _, m := range target.ABI.Methods {
			isInvariant := false
			for _, inv := range target.Invariants {
				if m.Name == inv {
					isInvariant = true
					break
				}
			}
			if !isInvariant && !m.IsConstant() {
				methods = append(methods, m)
			}
		}

		// 4. Setup Oracle
		oracle := fuzzer.NewOracle(executor, target.ABI, target.Invariants)

		if len(methods) == 0 {
			log.Printf("No mutable methods to fuzz for %s. Skipping.", target.Name)
			continue
		}

		mutator := fuzzer.NewMutator(methods, time.Now().UnixNano())

		// 5. Run Engine
		engine := fuzzer.NewEngine(executor, mutator, oracle)
		engine.Run(*timeout)
	}
}
