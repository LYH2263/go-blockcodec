package blockcodec
const restartInterval = 16
const readInterval = 32
type Block struct { keys []string; restarts []int }
func (b *Block) Add(key string) {
	if len(b.keys)%restartInterval == 0 { b.restarts = append(b.restarts, len(b.keys)) }
	b.keys = append(b.keys, key)
}
func (b Block) RestartAt(i int) int {
	idx := i / readInterval
	if idx >= len(b.restarts) { return 0 }
	return b.restarts[idx]
}
