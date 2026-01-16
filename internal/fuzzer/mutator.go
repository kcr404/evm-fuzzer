package fuzzer

import (
	"math/rand"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

type Mutator struct {
	Methods []abi.Method
	Rng     *rand.Rand
}

func NewMutator(methods []abi.Method, seed int64) *Mutator {
	if len(methods) == 0 {
		return nil
	}
	return &Mutator{
		Methods: methods,
		Rng:     rand.New(rand.NewSource(seed)),
	}
}

func (m *Mutator) Mutate(seq Sequence, other *Sequence) Sequence {
	// 4 basic mutations: ChangeArg, InsertCall, RemoveCall, SwapCalls
	// 2 advanced mutations (if other provided): Splice, Crossover

	candidates := 4
	if other != nil && len(other.Calls) > 0 {
		candidates = 6
	}

	// If sequence is empty, we must Insert or Splice (if other has calls)
	if len(seq.Calls) == 0 {
		if other != nil && len(other.Calls) > 0 && m.Rng.Intn(2) == 0 {
			// Splice empty with other -> essentially suffix of other
			return m.Splice(seq, *other)
		}
		return m.InsertCall(seq)
	}

	choice := m.Rng.Intn(candidates)
	switch choice {
	case 0:
		return m.ChangeArgument(seq)
	case 1:
		return m.InsertCall(seq)
	case 2:
		return m.RemoveCall(seq)
	case 3:
		return m.SwapCalls(seq)
	case 4:
		return m.Splice(seq, *other)
	case 5:
		return m.Crossover(seq, *other)
	}
	return seq
}

func (m *Mutator) ChangeArgument(seq Sequence) Sequence {
	if len(seq.Calls) == 0 {
		return seq
	}
	newSeq := seq.Clone()
	idx := m.Rng.Intn(len(newSeq.Calls))
	call := &newSeq.Calls[idx]

	if len(call.Args) == 0 {
		return newSeq
	}
	argIdx := m.Rng.Intn(len(call.Args))
	// Re-generate random argument
	call.Args[argIdx] = GenerateRandomArg(call.Method.Inputs[argIdx].Type, m.Rng)
	return newSeq
}

func (m *Mutator) InsertCall(seq Sequence) Sequence {
	newSeq := seq.Clone()
	// Pick random method
	method := m.Methods[m.Rng.Intn(len(m.Methods))]
	args := GenerateRandomArgs(method, m.Rng)

	call := Call{
		Caller: common.HexToAddress("0x1000"), // Fixed caller for now, or randomize if we track multiple senders
		Method: method,
		Args:   args,
	}

	// Insert at random position
	if len(newSeq.Calls) == 0 {
		newSeq.Calls = []Call{call}
	} else {
		insertIdx := m.Rng.Intn(len(newSeq.Calls) + 1)
		newSeq.Calls = append(newSeq.Calls[:insertIdx], append([]Call{call}, newSeq.Calls[insertIdx:]...)...)
	}
	return newSeq
}

func (m *Mutator) RemoveCall(seq Sequence) Sequence {
	if len(seq.Calls) == 0 {
		return seq
	}
	newSeq := seq.Clone()
	idx := m.Rng.Intn(len(newSeq.Calls))
	newSeq.Calls = append(newSeq.Calls[:idx], newSeq.Calls[idx+1:]...)
	return newSeq
}

func (m *Mutator) SwapCalls(seq Sequence) Sequence {
	if len(seq.Calls) < 2 {
		return seq
	}
	newSeq := seq.Clone()
	i := m.Rng.Intn(len(newSeq.Calls))
	j := m.Rng.Intn(len(newSeq.Calls))
	newSeq.Calls[i], newSeq.Calls[j] = newSeq.Calls[j], newSeq.Calls[i]
	return newSeq
}

func (m *Mutator) Splice(seq Sequence, other Sequence) Sequence {
	newSeq := Sequence{}

	// Cut points
	idx1 := 0
	if len(seq.Calls) > 0 {
		idx1 = m.Rng.Intn(len(seq.Calls) + 1)
	}

	idx2 := 0
	if len(other.Calls) > 0 {
		idx2 = m.Rng.Intn(len(other.Calls) + 1)
	}

	// Create new calls: seq[:idx1] + other[idx2:]

	// Copy first part
	for i := 0; i < idx1; i++ {
		newSeq.Calls = append(newSeq.Calls, seq.Calls[i]) // Simple check: Call is value type? Yes (args slice Ref)
		// We might need to deep copy args if we mutate them later.
		// Since we always re-clone on selection, shallow copy of Call struct is risky if map/slice fields.
		// Call struct has `Args []interface{}`. We should copy it.
	}

	// Copy second part
	for i := idx2; i < len(other.Calls); i++ {
		newSeq.Calls = append(newSeq.Calls, other.Calls[i])
	}

	// We should ensure deep copy of calls in the new sequence to avoid side effects
	// Although Clone() at top level handles it, combining raw calls needs simple copy loop.
	// Actually, easier:

	res := Sequence{}
	res.Calls = make([]Call, 0, idx1+(len(other.Calls)-idx2))

	// Helper to deep copy call
	deepCopyCall := func(c Call) Call {
		newArgs := make([]interface{}, len(c.Args))
		copy(newArgs, c.Args)
		return Call{
			Caller: c.Caller,
			Method: c.Method, // Method is static struct mostly
			Args:   newArgs,
		}
	}

	for i := 0; i < idx1; i++ {
		res.Calls = append(res.Calls, deepCopyCall(seq.Calls[i]))
	}
	for i := idx2; i < len(other.Calls); i++ {
		res.Calls = append(res.Calls, deepCopyCall(other.Calls[i]))
	}

	return res
}

func (m *Mutator) Crossover(seq Sequence, other Sequence) Sequence {
	// Insert a segment from other into seq
	if len(other.Calls) == 0 {
		return seq
	}

	// Define segment from other
	start := m.Rng.Intn(len(other.Calls))
	end := start + 1
	if len(other.Calls) > start+1 {
		end = start + 1 + m.Rng.Intn(len(other.Calls)-start)
	}

	// Insert point in seq
	insertAt := 0
	if len(seq.Calls) > 0 {
		insertAt = m.Rng.Intn(len(seq.Calls) + 1)
	}

	res := Sequence{}
	// Helper to deep copy call (duplicated logic, should refactor if rigorous, but fine here)
	deepCopyCall := func(c Call) Call {
		newArgs := make([]interface{}, len(c.Args))
		copy(newArgs, c.Args)
		return Call{
			Caller: c.Caller,
			Method: c.Method,
			Args:   newArgs,
		}
	}

	// seq[:insertAt]
	for i := 0; i < insertAt; i++ {
		res.Calls = append(res.Calls, deepCopyCall(seq.Calls[i]))
	}

	// other[start:end]
	for i := start; i < end; i++ {
		res.Calls = append(res.Calls, deepCopyCall(other.Calls[i]))
	}

	// seq[insertAt:]
	for i := insertAt; i < len(seq.Calls); i++ {
		res.Calls = append(res.Calls, deepCopyCall(seq.Calls[i]))
	}

	return res
}
