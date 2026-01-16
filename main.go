package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

func main() {
	targetPath := "contracts"
	if len(os.Args) > 1 {
		targetPath = os.Args[1]
	}

	// 1. Compile
	fmt.Printf("Compiling contracts in %s...\n", targetPath)
	contracts, err := Compile(targetPath)
	if err != nil {
		log.Fatalf("Compilation failed: %v", err)
	}

	var targets []*Contract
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
		executor, err := NewEVMExecutor(target.BinRuntime)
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
		oracle := NewOracle(executor, target.ABI, target.Invariants)

		if len(methods) == 0 {
			log.Printf("No mutable methods to fuzz for %s. Skipping.", target.Name)
			continue
		}

		mutator := NewMutator(methods, time.Now().UnixNano())

		// 5. Run Engine
		engine := NewEngine(executor, mutator, oracle)
		engine.Run(1 * time.Minute) // Short run for demo
	}
}
