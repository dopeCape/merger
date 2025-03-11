package utils

import (
	"fmt"
	"time"
)

// GetTimestamp returns the current timestamp as a string
func GetTimestamp() string {
	return fmt.Sprintf("Current time: %s", time.Now().Format(time.RFC3339))
}
