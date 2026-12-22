//go:build !linux || !arm

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "daily-rm-launcher runs on the reMarkable tablet")
	os.Exit(1)
}
