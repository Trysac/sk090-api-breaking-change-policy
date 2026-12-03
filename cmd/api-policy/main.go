// Command api-policy classifies API contract changes; see the package documentation.
package main

import (
	"os"

	apibreakingchangepolicy "github.com/Trysac/sk090-api-breaking-change-policy"
)

func main() {
	os.Exit(apibreakingchangepolicy.Run(os.Args[1:], os.Stdout, os.Stderr, os.ReadFile))
}
