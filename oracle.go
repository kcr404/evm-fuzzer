package main

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type Oracle struct {
	Executor   *EVMExecutor
	ABI        abi.ABI
	Invariants []string
}

func NewOracle(executor *EVMExecutor, contractABI abi.ABI, invariants []string) *Oracle {
	return &Oracle{
		Executor:   executor,
		ABI:        contractABI,
		Invariants: invariants,
	}
}

func (o *Oracle) Check() bool {
	// contractAddr is stored in Executor too, but we can access it from there?
	// Executor is minimal. Let's make sure we know the contract address.
	// In evm.go, we defined contractAddr = 0x2000.

	contractAddr := o.Executor.contract

	for _, name := range o.Invariants {
		method := o.ABI.Methods[name]

		// Pack call
		input := method.ID // No args for invariants

		// Execute call (static call view)
		// We reuse the Executor's state but do a "Call" that doesn't persist changes?
		// Actually invariants should NOT change state.
		// We need `Call` method on Executor exposed that just runs on current state.

		// Let's rely on vm Call to not change state if we use StaticCall?
		// Or just execute it and since it's "view", it shouldn't change state.
		// We need to invoke `evm.StaticCall` ideally.
		// For simplicity, let's use the same `evm.Call` logic effectively but discard changes?
		// But `evm.Call` in `ExecuteSequence` is wrapped in a loop.
		// Let's add `ExecuteView` to EVMExecutor.

		res, success := o.Executor.CallView(contractAddr, input)
		if !success {
			// Invariant call reverted -> failure? Or just error?
			// Revert in invariant = failure usually.
			return false
		}

		// Unpack bool
		out, err := method.Outputs.Unpack(res)
		if err != nil {
			return false
		}
		if val, ok := out[0].(bool); !ok || !val {
			return false
		}
	}
	return true
}
