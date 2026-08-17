package blockcodec_test
import ("testing"; "github.com/LYH2263/go-blockcodec/internal/blockcodec")
func TestRestartStride(t *testing.T) {
	var b blockcodec.Block
	for i := 0; i < 40; i++ { b.Add(string(rune('a'+i%26))) }
	if b.RestartAt(32) != 32 { t.Fatalf("restart wrong") }
}
