package renderutil

import (
	"strconv"
	"strings"
	"testing"
)

// Each frame appends a token to a mixed Markdown transcript. Cycle through
// 32 frames so document size stays comparable across benchmark runs.
func BenchmarkMarkdownStream(b *testing.B) {
	const block = "## Changes\n\n- 更新 **parser**\n- verify output\n\n" +
		"~~~go\nfmt.Println(42)\n~~~\n\n| Key | Value |\n| --- | --- |\n| status | ready |\n\n"
	for _, blocks := range []int{10, 1000} {
		b.Run(strconv.Itoa(blocks), func(b *testing.B) {
			r := NewMarkdownRenderer(60)
			base := strings.Repeat(block, blocks)
			raw := base + strings.Repeat("token ", 32)
			for name, render := range map[string]func(string) string{
				"full":        func(frame string) string { return WrapANSI(RenderMarkdown(frame, 60), 60) },
				"incremental": r.RenderWrapped,
			} {
				b.Run(name, func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; b.Loop(); i++ {
						frame := raw[:len(base)+6*(1+i%32)]
						render(frame)
					}
				})
			}
		})
	}
}
