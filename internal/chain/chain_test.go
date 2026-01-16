package chain

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
)

func TestChain_BasicOperations(t *testing.T) {
	// 1. Setup Genesis
	sender := common.HexToAddress("0x1000")
	receiver := common.HexToAddress("0x2000")

	alloc := make(core.GenesisAlloc)
	alloc[sender] = core.GenesisAccount{
		Balance: new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether)),
	}

	// 2. Initialize Chain
	testChain, err := NewTestChain(alloc)
	if err != nil {
		t.Fatalf("Failed to create chain: %v", err)
	}

	// 3. Verify Genesis Balance
	bal := testChain.StateDB.GetBalance(sender)
	expected := uint256.MustFromBig(new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether)))
	if bal.Cmp(expected) != 0 {
		t.Errorf("Genesis balance mismatch: got %v, want %v", bal, expected)
	}

	// 4. Test Transfer (ExecuteTx)
	value := big.NewInt(1000)
	// Transfer from Sender to Receiver
	// We need to set nonce first if we want strict nonce checks, but StateDB handles it for us via SetNonce in Deploy
	// Here we just call ExecuteTx directly.
	// ExecuteTx uses evm.Call, which should handle value transfer.

	_, _, err = testChain.ExecuteTx(sender, &receiver, value, nil, nil)
	if err != nil {
		t.Fatalf("Transfer failed: %v", err)
	}

	// 5. Verify Balances after Transfer
	senderBal := testChain.StateDB.GetBalance(sender)
	receiverBal := testChain.StateDB.GetBalance(receiver)

	// Expected: Genesis - 1000
	// Note: Gas is also deducted! ExecuteTx returns gas used.
	// Wait, evm.Call deducts gas from sender? Yes.
	// So exact balance check is tricky unless we know gas cost.

	if receiverBal.Cmp(uint256.MustFromBig(value)) != 0 {
		t.Errorf("Receiver balance mismatch: got %v, want %v", receiverBal, value)
	}

	if senderBal.Cmp(expected) >= 0 {
		t.Errorf("Sender balance should have decreased")
	}

	t.Logf("Sender Balance: %v", senderBal)
	t.Logf("Receiver Balance: %v", receiverBal)
}

func TestChain_SnapshotRevert(t *testing.T) {
	// Setup
	sender := common.HexToAddress("0x1000")
	alloc := make(core.GenesisAlloc)
	alloc[sender] = core.GenesisAccount{Balance: uint256.MustFromBig(big.NewInt(1000)).ToBig()}

	testChain, _ := NewTestChain(alloc)

	// Take Snapshot
	snap := testChain.Snapshot()

	// Modify State (Set Code)
	testChain.StateDB.SetCode(sender, []byte{0xDE, 0xAD, 0xBE, 0xEF}, 0)
	if len(testChain.StateDB.GetCode(sender)) == 0 {
		t.Fatalf("Code not set")
	}

	// Revert
	testChain.RevertToSnapshot(snap)

	// Verify State Reverted
	if len(testChain.StateDB.GetCode(sender)) != 0 {
		t.Errorf("State did not revert correctly, code still exists")
	}
}
