package agentui

import (
	"strconv"
	"strings"
	"testing"
)

type renderCounter struct{ bytes, writes int }

func (c *renderCounter) Write(data []byte) (int, error) {
	c.bytes += len(data)
	c.writes++
	return len(data), nil
}

// Use prebuilt frames to isolate the cost of updating the final row.
func BenchmarkStreamTail(b *testing.B) {
	for _, rows := range []int{10000, 100000} {
		b.Run(strconv.Itoa(rows), func(b *testing.B) {
			prefix := strings.Repeat("response text with 中文 and spaces\n", rows-1)
			frames := [2]Model{recordModel{view: prefix + "token A"}, recordModel{view: prefix + "token B"}}
			var out renderCounter
			p := NewProgram(frames[1], WithOutput(&out))
			p.setTerminalSize(100, 40)
			p.render()
			out = renderCounter{}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				p.model = frames[i%2]
				p.render()
			}
			b.ReportMetric(float64(out.bytes)/float64(b.N), "output-B/op")
			b.ReportMetric(float64(out.writes)/float64(b.N), "writes/op")
		})
	}
}
