package battery

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Percent reads the tablet battery charge, or -1 when unavailable.
func Percent() int {
	matches, _ := filepath.Glob("/sys/class/power_supply/*/capacity")
	for _, path := range matches {
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err == nil && n >= 0 && n <= 100 {
			return n
		}
	}
	return -1
}
