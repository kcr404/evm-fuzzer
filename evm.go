package main

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/triedb"
	"github.com/holiman/uint256"
)

type ExecutionResult struct {
	Failed     bool
	Coverage   *Coverage
	ReturnData []byte
	Revert     bool
}

type EVMExecutor struct {
	stateDB     *state.StateDB
	contract    common.Address
	sender      common.Address
	chainConfig *params.ChainConfig
}

type AccountRef common.Address

func (ar AccountRef) Address() common.Address { return (common.Address)(ar) }

func NewEVMExecutor(bytecode string) (*EVMExecutor, error) {
	db := rawdb.NewMemoryDatabase()
	// db is ethdb.Database
	// triedb.NewDatabase(db, config)
	// We need to create a triedb wrapper
	tdb := triedb.NewDatabase(db, nil) // Assuming nil config is fine

	// state.NewDatabase(tdb, snapshotTree)
	// We can pass nil for snapshot tree?
	sdb := state.NewDatabase(tdb, nil)

	// state.New(root, db)
	stateDB, err := state.New(common.Hash{}, sdb)
	if err != nil {
		return nil, err
	}

	sender := common.HexToAddress("0x1000")
	amount := uint256.NewInt(0)
	amount.SetUint64(10000000000000000000)
	stateDB.AddBalance(sender, amount, tracing.BalanceChangeUnspecified)

	contractAddr := common.HexToAddress("0x2000")
	code := common.Hex2Bytes(bytecode)
	stateDB.SetCode(contractAddr, code, tracing.CodeChangeUnspecified)

	return &EVMExecutor{
		stateDB:     stateDB,
		contract:    contractAddr,
		sender:      sender,
		chainConfig: params.AllEthashProtocolChanges,
	}, nil
}

func (e *EVMExecutor) ExecuteSequence(seq Sequence) *ExecutionResult {
	snap := e.stateDB.Snapshot()
	defer e.stateDB.RevertToSnapshot(snap)

	result := &ExecutionResult{
		Coverage: NewCoverage(),
	}

	for _, call := range seq.Calls {
		input, err := call.Method.Inputs.Pack(call.Args...)
		if err != nil {
			result.Failed = true
			return result
		}
		input = append(call.Method.ID, input...)

		context := vm.BlockContext{
			CanTransfer: core.CanTransfer,
			Transfer:    core.Transfer,
			GetHash:     func(n uint64) common.Hash { return common.Hash{} },
			Coinbase:    common.Address{},
			BlockNumber: big.NewInt(1),
			Time:        1000,
			Difficulty:  big.NewInt(0),
			BaseFee:     big.NewInt(0),
			GasLimit:    10000000,
		}

		txContext := vm.TxContext{
			Origin:   call.Caller,
			GasPrice: big.NewInt(1),
		}

		// vm.NewEVM(BlockContext, StateDB, ChainConfig, Config)
		// We set TxContext manually if NewEVM doesn't take it?
		// Actually, if NewEVM dropped TxContext, it implies we might need to set it on the returned object
		// Or it's part of BlockContext (but we didn't see it there).
		// Let's assume NewEVM returns *EVM, and we can set evm.TxContext = ... ?
		// Or call evm.Reset(txContext, stateDB) ?

		evmObj := vm.NewEVM(context, e.stateDB, e.chainConfig, vm.Config{
			Tracer: NewCoverageTracer(result.Coverage),
		})

		// Set TxContext directly if field is exported
		evmObj.TxContext = txContext

		// Setup TxContext after creation?
		// evmObj.Reset(txContext, e.stateDB)

		// callerRef := AccountRef(call.Caller)

		value := uint256.NewInt(0)
		if call.Method.Payable {
			value.SetUint64(100)
			e.stateDB.AddBalance(call.Caller, value, tracing.BalanceChangeUnspecified)
		}

		ret, _, err := evmObj.Call(call.Caller, e.contract, input, 10000000, value)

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

func (e *EVMExecutor) CallView(addr common.Address, input []byte) ([]byte, bool) {
	context := vm.BlockContext{
		CanTransfer: core.CanTransfer,
		Transfer:    core.Transfer,
		GetHash:     func(n uint64) common.Hash { return common.Hash{} },
		Coinbase:    common.Address{},
		BlockNumber: big.NewInt(1),
		Time:        1000,
		Difficulty:  big.NewInt(0),
		BaseFee:     big.NewInt(0),
		GasLimit:    10000000,
	}
	// TxContext is relevant for view? Origin usually 0.
	txContext := vm.TxContext{
		Origin:   common.Address{},
		GasPrice: big.NewInt(1),
	}

	evmObj := vm.NewEVM(context, e.stateDB, e.chainConfig, vm.Config{})
	evmObj.TxContext = txContext

	// evmObj.Reset(txContext, e.stateDB)

	// callerRef := AccountRef(common.Address{})
	ret, _, err := evmObj.StaticCall(common.Address{}, addr, input, 10000000)

	return ret, err == nil
}
