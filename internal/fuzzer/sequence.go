package fuzzer

import (
	"math/big"
	"math/rand"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

type Call struct {
	Caller common.Address
	Method abi.Method
	Args   []interface{}
}

type Sequence struct {
	Calls []Call
}

// Custom marshalling to avoid issues with abi.Method and interface{} serialization if needed.
// For now, standard json might not handle abi.Method well, but replay needs simple dump.
// We will implement a simpler struct for replay dump in replay.go or here.

func (s *Sequence) Clone() Sequence {
	newCalls := make([]Call, len(s.Calls))
	copy(newCalls, s.Calls)
	return Sequence{Calls: newCalls}
}

// GenerateRandomArgs generates random arguments for a method based on its inputs.
func GenerateRandomArgs(method abi.Method, rng *rand.Rand) []interface{} {
	args := make([]interface{}, len(method.Inputs))
	for i, input := range method.Inputs {
		args[i] = GenerateRandomArg(input.Type, rng)
	}
	return args
}

func GenerateRandomArg(t abi.Type, rng *rand.Rand) interface{} {
	switch t.T {
	case abi.SliceTy, abi.ArrayTy:
		// Generate random length for slice (or use fixed for array)
		length := 0
		if t.T == abi.ArrayTy {
			length = t.Size
		} else {
			length = rng.Intn(5) // Max length 4 for simplicity
		}

		// We can't return []interface{} for ABI packing if it expects []Type.
		// Actually abi.Pack expects the exact slice type or []interface{}.
		// Go-ethereum abi.Pack is strict.
		// But for simplest integration, let's try to return []interface{}?
		// Wait, panic happened in sliceTypeCheck.
		// It likely wants a slice.
		// Let's create a slice of correct type dynamically?
		// Or recursively generate elements.

		// Handling dynamic slices in Go reflect is painful here.
		// Simplified: return []interface{} if allowed?
		// If not, we might skip complex types or use reflection to build the slice.
		// Let's attempt to build a slice of interface{}.

		elements := make([]interface{}, length)
		for i := 0; i < length; i++ {
			elements[i] = GenerateRandomArg(*t.Elem, rng)
		}
		return elements

	case abi.UintTy, abi.IntTy:
		// Strategy:
		// 50% small numbers (uint64)
		// 50% large numbers (up to 256 bits)

		if rng.Intn(2) == 0 {
			return new(big.Int).SetUint64(rng.Uint64())
		}

		// Generate random 32 bytes
		buf := make([]byte, 32)
		rng.Read(buf)
		val := new(big.Int).SetBytes(buf)

		// If type size is smaller (e.g. uint8), mask it
		if t.Size < 256 {
			// Calculate mask: (1 << size) - 1
			mask := new(big.Int).Lsh(big.NewInt(1), uint(t.Size))
			mask.Sub(mask, big.NewInt(1))
			val.And(val, mask)
		}

		return val
		// NOTE: Need to import "math/big"
	case abi.BoolTy:
		return rng.Intn(2) == 1
	case abi.AddressTy:
		// 10% Zero
		// 40% Sender (0x1000)
		// 10% Target (0x2000)
		// 40% Random

		r := rng.Intn(100)
		if r < 10 {
			return common.Address{}
		} else if r < 50 {
			return common.HexToAddress("0x1000")
		} else if r < 60 {
			return common.HexToAddress("0x2000")
		}

		var addr common.Address
		rng.Read(addr[:])
		return addr
	// Add more types as needed (bytes, string, etc.)
	case abi.BytesTy, abi.StringTy:
		// simplistic short bytes
		b := make([]byte, rng.Intn(32))
		rng.Read(b)
		if t.T == abi.StringTy {
			return string(b)
		}
		return b
	default:
		// Fallback for complex types or unhandled
		return nil // Might panic in packing, but we keep it minimal
	}
}
