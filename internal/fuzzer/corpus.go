package fuzzer

import (
	"log"
	"math/rand"
)

type Corpus struct {
	Sequences []Sequence
	GlobalCov *Coverage
	Rng       *rand.Rand
}

func NewCorpus(seed int64) *Corpus {
	return &Corpus{
		Sequences: make([]Sequence, 0),
		GlobalCov: NewCoverage(),
		Rng:       rand.New(rand.NewSource(seed)),
	}
}

// Add checks if the sequence covered new paths. If so, it adds it to the corpus.
// Returns true if added (interesting).
func (c *Corpus) Add(seq Sequence, result *ExecutionResult) bool {
	if result.Coverage == nil {
		return false
	}

	if result.Coverage.Expand(c.GlobalCov) {
		c.Sequences = append(c.Sequences, seq.Clone())
		c.GlobalCov.Merge(result.Coverage)
		if len(c.Sequences)%10 == 0 {
			log.Printf("Corpus size: %d, Coverage: %d PCs", len(c.Sequences), len(c.GlobalCov.PCs))
		}
		return true
	}
	return false
}

func (c *Corpus) Choose() Sequence {
	if len(c.Sequences) == 0 {
		return Sequence{}
	}
	idx := c.Rng.Intn(len(c.Sequences))
	return c.Sequences[idx].Clone()
}
