package fuzzer

type Coverage struct {
	PCs map[uint64]bool
}

func NewCoverage() *Coverage {
	return &Coverage{
		PCs: make(map[uint64]bool),
	}
}

func (c *Coverage) Merge(other *Coverage) {
	for pc := range other.PCs {
		c.PCs[pc] = true
	}
}

func (c *Coverage) Expand(global *Coverage) bool {
	expanded := false
	for pc := range c.PCs {
		if !global.PCs[pc] {
			expanded = true
			break
		}
	}
	return expanded
}
