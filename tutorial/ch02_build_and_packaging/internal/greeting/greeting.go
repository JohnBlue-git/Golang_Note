package greeting

import (
	"fmt"
	"strings"
)

func Message(name string) string {
	return fmt.Sprintf("Hello, %s", normalizeName(name))
}

func normalizeName(name string) string {
	return strings.TrimSpace(name)
}
