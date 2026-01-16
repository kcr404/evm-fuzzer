package fuzzer

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"

	"evm-fuzzer/internal/chain"
)

type ExecutionResult struct {
	Failed     bool
	Coverage   *Coverage
	ReturnData []byte
	Revert     bool
}

type EVMExecutor struct {
	Chain     *chain.TestChain
	LastObj   *vm.EVM
	LastState *state.StateDB
	contract  common.Address
	sender    common.Address
}

func NewEVMExecutor(bin []byte) (*EVMExecutor, error) {
	sender := common.HexToAddress("0x1000")
	alloc := make(core.GenesisAlloc)
	alloc[sender] = core.GenesisAccount{
		Balance: new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether)),
	}

	chainObj, err := chain.NewTestChain(alloc)
	if err != nil {
		return nil, err
	}

	// Deploy contract directly
	contractAddr := common.HexToAddress("0x2000")
	chainObj.StateDB.SetCode(contractAddr, bin, tracing.CodeChangeUnspecified)

	return &EVMExecutor{
		Chain:    chainObj,
		contract: contractAddr,
		sender:   sender,
	}, nil
}

func (e *EVMExecutor) ExecuteSequence(seq Sequence) *ExecutionResult {
	// We do NOT revert here anymore. The caller (Engine) is responsible for state lifecycle (Snapshot/Revert).
	// This allows checking invariants on the modified state.

	result := &ExecutionResult{
		Coverage: NewCoverage(),
	}

	tracer := NewCoverageTracer(result.Coverage)

	for _, call := range seq.Calls {
		input, err := call.Method.Inputs.Pack(call.Args...)
		if err != nil {
			result.Failed = true
			return result
		}
		input = append(call.Method.ID, input...)

		value := big.NewInt(0)
		if call.Method.Payable {
			value.SetInt64(100)
		}

		val256, _ := uint256.FromBig(value)

		e.Chain.StateDB.AddBalance(call.Caller, val256, tracing.BalanceChangeUnspecified)

		ret, _, err := e.Chain.ExecuteTx(call.Caller, &e.contract, value, input, tracer)

		result.ReturnData = ret
		if err != nil {
			result.Revert = true
			break
		}
	}

	return result
}

func NewCoverageTracer(cov *Coverage) *tracing.Hooks {
	return &tracing.Hooks{
		OnOpcode: func(pc uint64, op byte, gas, cost uint64, scope tracing.OpContext, rData []byte, depth int, err error) {
			cov.PCs[pc] = true
		},
	}
}

func (e *EVMExecutor) CallView(addr common.Address, input []byte) ([]byte, error) {
	snap := e.Chain.Snapshot()
	defer e.Chain.RevertToSnapshot(snap)

	ret, _, err := e.Chain.ExecuteTx(common.Address{}, &addr, big.NewInt(0), input, nil)
	return ret, err
}
