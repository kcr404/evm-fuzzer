package fuzzer

import (
	"encoding/json"
	"fmt"
	"os"
)

func DumpReplay(seq Sequence, seed int64) {
	// Simplified dump
	data, _ := json.MarshalIndent(seq, "", "  ")
	fmt.Printf("Failing Sequence:\n%s\n", string(data))

	os.WriteFile("replay.json", data, 0644)
}
