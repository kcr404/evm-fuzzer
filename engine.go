package main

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
		// Pick sequence
		parentSeq := e.corpus.Choose()

		// Mutate
		seq := e.mutator.Mutate(parentSeq)

		// Execute
		result := e.executor.ExecuteSequence(seq)

		// Check Oracle (Invariants)
		if !e.oracle.Check() {
			fmt.Printf("Invariant failed! Sequence length: %d\n", len(seq.Calls))
			e.failing = &seq
			DumpReplay(seq, e.mutator.Rng.Int63())
			return
		}

		// Feedback -> Corpus
		e.corpus.Add(seq, result)

		if iters%1000 == 0 {
			// fmt.Printf("Iters: %d\n", iters)
		}
	}
	fmt.Println("Fuzzing finished (timeout). No bugs found.")
}
