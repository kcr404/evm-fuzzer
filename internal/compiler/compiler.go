package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

type Contract struct {
	Name       string
	ABI        abi.ABI
	Bin        string
	BinRuntime string
	SrcMap     string
	Invariants []string
}

type SolcOutput struct {
	Contracts map[string]struct {
		Bin        string          `json:"bin"`
		BinRuntime string          `json:"bin-runtime"`
		Abi        json.RawMessage `json:"abi"`
	} `json:"contracts"`
}

func Compile(path string) ([]*Contract, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	var files []string

	if info.IsDir() {
		// Find all .sol files
		files, err = filepath.Glob(filepath.Join(path, "*.sol"))
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("no sol files found in %s", path)
		}
	} else {
		if !strings.HasSuffix(path, ".sol") {
			return nil, fmt.Errorf("provided file is not a solidity contract: %s", path)
		}
		files = []string{path}
	}

	args := []string{"--evm-version", "paris", "--combined-json", "bin,bin-runtime,abi"}
	args = append(args, files...)
	cmd := exec.Command("./solc", args...)
	// solc needs to find imports? If single file, we might needed ./solc to be in root
	// but command is likely run from root.
	// If workDir is used for cmd.Dir, then files need to be relative?
	// Let's NOT set cmd.Dir if we pass absolute paths or paths relative to root.
	// We expect user to run from root of repo usually.
	// But `solc` binary is in root.
	// If we change Dir, `./solc` might not be found.
	// Let's keep Dir as current PWD (root) and pass paths.
	// Assuming `path` is relative to root.

	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("solc failed: %v", err)
	}

	var solcOut SolcOutput
	if err := json.Unmarshal(out, &solcOut); err != nil {
		return nil, fmt.Errorf("failed to unmarshal solc output: %v", err)
	}

	var contracts []*Contract
	for name, c := range solcOut.Contracts {
		// name is usually path/to/file.sol:ContractName which we might want to clean up or just use
		// For simplicity, we just take the contract name part if needed,
		// but for now keeping it as is or simplifying for main contract detection might be needed.
		// Let's expect the user to provide the target contract or we just pick the one with invariants?
		// The prompt says "One contract". So we might just process all and let main pick.

		// Skip empty bin/abi
		if c.Bin == "" || len(c.Abi) == 0 {
			continue
		}

		parsedABI, err := abi.JSON(bytes.NewReader(c.Abi))
		if err != nil {
			log.Printf("Failed to parse ABI for %s: %v", name, err)
			continue
		}

		contract := &Contract{
			Name:       name,
			ABI:        parsedABI,
			Bin:        c.Bin,
			BinRuntime: c.BinRuntime,
			SrcMap:     "", // Removed srcmap-runtime for brevity
		}

		for methodName, method := range parsedABI.Methods {
			if strings.HasPrefix(methodName, "invariant_") &&
				method.IsConstant() &&
				len(method.Inputs) == 0 &&
				len(method.Outputs) == 1 &&
				method.Outputs[0].Type.T == abi.BoolTy {
				contract.Invariants = append(contract.Invariants, methodName)
			}
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}
