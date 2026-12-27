package testutil_test

import (
	"testing"

	"github.com/CaliLuke/loom/codegen/testutil"
)

// Example: Basic usage with AssertString
func TestBasicUsage(t *testing.T) {
	// Generate some code
	code := `package main

func main() {
	fmt.Println("Hello, World!")
}
`

	// Compare with golden file
	testutil.AssertString(t, "testdata/golden/hello_world.go.golden", code)
}

// Example: Format-aware comparisons
func TestFormatAwareComparisons(t *testing.T) {
	// Test Go code - automatically formatted (auto-detected by .go.golden)
	goCode := `package main
import "fmt"
func main(){fmt.Println("unformatted")}`

	testutil.AssertGo(t, "testdata/golden/formatted.go.golden", goCode)

	// Test JSON - automatically pretty-printed (auto-detected by .json.golden)
	jsonData := []byte(`{"name":"test","value":42,"items":["a","b","c"]}`)

	testutil.AssertJSON(t, "testdata/golden/config.json.golden", jsonData)
}
