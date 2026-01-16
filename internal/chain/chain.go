package chain

import (
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/triedb"
	"github.com/holiman/uint256"
)

type AccountRef common.Address

func (ar AccountRef) Address() common.Address { return (common.Address)(ar) }

// TestChain is a minimal local blockchain for fuzzing.
type TestChain struct {
	StateDB *state.StateDB
	DB      state.Database

	// Chain configuration
	ChainConfig *params.ChainConfig

	// Current block context
	Header *types.Header

	// Transactions in the current pending block
	PendingTxs []*types.Transaction

	// Genesis allocation
	GenesisAlloc core.GenesisAlloc
}

func NewTestChain(alloc core.GenesisAlloc) (*TestChain, error) {
	db := rawdb.NewMemoryDatabase()
	tdb := triedb.NewDatabase(db, nil)
	sdb := state.NewDatabase(tdb, nil)

	genesis := core.Genesis{
		Config:   params.AllEthashProtocolChanges,
		Alloc:    alloc,
		GasLimit: 30_000_000,
	}

	genesisBlock := genesis.MustCommit(db, tdb)

	stateDB, err := state.New(genesisBlock.Root(), sdb)
	if err != nil {
		return nil, err
	}

	return &TestChain{
		StateDB:      stateDB,
		DB:           sdb,
		ChainConfig:  params.AllEthashProtocolChanges,
		Header:       genesisBlock.Header(),
		PendingTxs:   make([]*types.Transaction, 0),
		GenesisAlloc: alloc,
	}, nil
}

func (tc *TestChain) StartNewBlock() {
	newHeader := &types.Header{
		ParentHash: tc.Header.Hash(),
		Number:     new(big.Int).Add(tc.Header.Number, common.Big1),
		Time:       uint64(time.Now().Unix()),
		GasLimit:   tc.Header.GasLimit,
		Coinbase:   tc.Header.Coinbase,
		BaseFee:    big.NewInt(0),
	}
	tc.Header = newHeader
	tc.PendingTxs = make([]*types.Transaction, 0)
}

func (tc *TestChain) PrepareContext(sender common.Address) (vm.BlockContext, vm.TxContext) {
	blockContext := vm.BlockContext{
		CanTransfer: core.CanTransfer,
		Transfer:    core.Transfer,
		GetHash:     func(n uint64) common.Hash { return common.Hash{} },
		Coinbase:    tc.Header.Coinbase,
		BlockNumber: tc.Header.Number,
		Time:        tc.Header.Time,
		Difficulty:  common.Big0,
		BaseFee:     tc.Header.BaseFee,
		GasLimit:    tc.Header.GasLimit,
	}

	txContext := vm.TxContext{
		Origin:   sender,
		GasPrice: big.NewInt(1),
	}

	return blockContext, txContext
}

func (tc *TestChain) ExecuteTx(from common.Address, to *common.Address, value *big.Int, data []byte, hooks *tracing.Hooks) ([]byte, uint64, error) {
	blockCtx, txCtx := tc.PrepareContext(from)

	evmCfg := vm.Config{}
	if hooks != nil {
		evmCfg.Tracer = hooks
	}

	// go-ethereum v1.16: NewEVM(blockCtx, stateDB, chainConfig, config)
	evm := vm.NewEVM(blockCtx, tc.StateDB, tc.ChainConfig, evmCfg)
	evm.TxContext = txCtx

	var ret []byte
	var leftOverGas uint64
	var err error

	gas := uint64(10_000_000)
	val256, _ := uint256.FromBig(value)

	// vm.AccountRef is often just the address cast or struct, checking types...
	// In many versions calls take 'vm.Caller` interface. common.Address implements it? No.
	// vm.AccountRef(addr) is a common pattern.

	// vm.Call in this version likely takes common.Address directly
	if to == nil {
		ret, _, leftOverGas, err = evm.Create(from, data, gas, val256)
	} else {
		ret, leftOverGas, err = evm.Call(from, *to, data, gas, val256)
	}

	// ReturnData handling
	return ret, gas - leftOverGas, err
}

func (tc *TestChain) Snapshot() int {
	return tc.StateDB.Snapshot()
}

func (tc *TestChain) RevertToSnapshot(snap int) {
	tc.StateDB.RevertToSnapshot(snap)
}

func (tc *TestChain) Deploy(from common.Address, bytecode []byte) (common.Address, error) {
	nonce := tc.StateDB.GetNonce(from)
	tc.StateDB.SetNonce(from, nonce+1, tracing.NonceChangeUnspecified)

	addr := crypto.CreateAddress(from, nonce)

	_, _, err := tc.ExecuteTx(from, nil, big.NewInt(0), bytecode, nil)
	if err != nil {
		return common.Address{}, err
	}
	return addr, nil
}
