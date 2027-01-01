package main

import (
	"fmt"
	"strings"
)

// synthDoc makes a document like the one of mdman's own benchmark: headings,
// text, code, tables and math.
func synthDoc(size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nLorem ipsum **dolor** sit amet, *consectetur* adipiscing elit, sed do `eiusmod` tempor incididunt ut labore et [dolore](https://example.com/) magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip.\n\n", i)
		if i%3 == 0 {
			b.WriteString("```js\nexport function debounce(fn, ms) {\n  let t = null;\n  return (...args) => {\n    clearTimeout(t);\n  };\n}\n```\n\n")
		}
		if i%4 == 0 {
			b.WriteString("| Column A | Column B |\n|---|---|\n| 1 | alpha |\n| 2 | beta |\n\n")
		}
		if i%5 == 0 {
			b.WriteString("- one\n- two\n  - nested\n- [x] done\n\n")
		}
	}
	return b.String()
}
