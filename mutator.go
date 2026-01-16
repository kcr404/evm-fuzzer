package main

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

func (m *Mutator) Mutate(seq Sequence) Sequence {
	// 4 mutations: ChangeArg, InsertCall, RemoveCall, SwapCalls
	// Pick one randomly

	// If sequence is empty, we must Insert.
	if len(seq.Calls) == 0 {
		return m.InsertCall(seq)
	}

	choice := m.Rng.Intn(4)
	switch choice {
	case 0:
		return m.ChangeArgument(seq)
	case 1:
		return m.InsertCall(seq)
	case 2:
		return m.RemoveCall(seq)
	case 3:
		return m.SwapCalls(seq)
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
