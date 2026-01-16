package main

import (
	"fmt"
	"time"
)

type Engine struct {
	corpus   []Sequence
	coverage *Coverage
	executor *EVMExecutor
	mutator  *Mutator
	oracle   *Oracle
	failing  *Sequence
}

func NewEngine(executor *EVMExecutor, mutator *Mutator, oracle *Oracle) *Engine {
	return &Engine{
		executor: executor,
		coverage: NewCoverage(),
		mutator:  mutator,
		oracle:   oracle,
	}
}

func (e *Engine) Run(duration time.Duration) {
	start := time.Now()
	// Seed corpus
	e.corpus = []Sequence{{}} // Start with empty sequence

	fmt.Println("Starting fuzzing...")

	iters := 0

	for time.Since(start) < duration {
		iters++
		// Pick sequence
		parentSeq := e.PickSequence()

		// Mutate
		seq := e.mutator.Mutate(parentSeq)

		// Execute
		result := e.executor.ExecuteSequence(seq)

		// Check Oracle (Invariants)
		// Oracle needs to check invariants.
		if !e.oracle.Check() {
			fmt.Printf("Invariant failed! Sequence length: %d\n", len(seq.Calls))
			e.failing = &seq
			DumpReplay(seq, e.mutator.Rng.Int63()) // Hack: seed usage
			return
		}

		// Coverage
		if result.Coverage.Expand(e.coverage) {
			e.coverage.Merge(result.Coverage)
			e.corpus = append(e.corpus, seq)
			fmt.Printf("New coverage! Corpus size: %d, Total PCs: %d\n", len(e.corpus), len(e.coverage.PCs))
		}

		if iters%1000 == 0 {
			// fmt.Printf("Iters: %d\n", iters)
		}
	}
	fmt.Println("Fuzzing finished (timeout). No bugs found.")
}

func (e *Engine) PickSequence() Sequence {
	if len(e.corpus) == 0 {
		return Sequence{}
	}
	// Random pick
	idx := e.mutator.Rng.Intn(len(e.corpus))
	return e.corpus[idx]
}
