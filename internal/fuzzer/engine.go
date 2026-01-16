package fuzzer

import (
	"fmt"
	"time"
)

type Engine struct {
	corpus   *Corpus
	executor *EVMExecutor
	mutator  *Mutator
	oracle   *Oracle
	failing  *Sequence
}

func NewEngine(executor *EVMExecutor, mutator *Mutator, oracle *Oracle) *Engine {
	return &Engine{
		executor: executor,
		corpus:   NewCorpus(mutator.Rng.Int63()),
		mutator:  mutator,
		oracle:   oracle,
	}
}

func (e *Engine) Run(duration time.Duration) {
	start := time.Now()

	// Seed corpus with empty sequence to start (or rely on Choose returning empty)
	// Actually, Choose returns empty if empty.

	fmt.Println("Starting fuzzing...")

	iters := 0

	for time.Since(start) < duration {
		iters++

		// Snapshot before execution
		snap := e.executor.Chain.Snapshot()

		// Pick sequence
		parentSeq := e.corpus.Choose()

		// Pick secondary sequence for advanced mutations
		otherSeq := e.corpus.Choose()

		// Mutate
		seq := e.mutator.Mutate(parentSeq, &otherSeq)

		// Execute
		result := e.executor.ExecuteSequence(seq)

		// Check for Panic (assert false, arithmetic overflow etc)
		// Panic signature: 0x4e487b71
		if result.Revert && len(result.ReturnData) >= 4 {
			// Check signature
			if result.ReturnData[0] == 0x4e && result.ReturnData[1] == 0x48 && result.ReturnData[2] == 0x7b && result.ReturnData[3] == 0x71 {
				fmt.Printf("Panic detected! Sequence length: %d\n", len(seq.Calls))
				e.failing = &seq
				DumpReplay(seq, e.mutator.Rng.Int63())
				return
			}
		}

		// Check Oracle (Invariants)
		if !e.oracle.Check() {
			fmt.Printf("Invariant failed! Sequence length: %d\n", len(seq.Calls))
			e.failing = &seq
			DumpReplay(seq, e.mutator.Rng.Int63())
			return
		}

		// Feedback -> Corpus
		e.corpus.Add(seq, result)

		// Revert state for next iteration
		e.executor.Chain.RevertToSnapshot(snap)

		if iters%1000 == 0 {
			fmt.Printf("Iters: %d, Corpus: %d\n", iters, len(e.corpus.Sequences))
		}
	}
	fmt.Println("Fuzzing finished (timeout). No bugs found.")
}
