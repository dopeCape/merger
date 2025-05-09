package utils

import (
	"encoding/json"
	"fmt"
	"io"
)

func Parse[T any](entity *T, body io.ReadCloser) error {
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("failed to read body: %w", err)
	}

	err = json.Unmarshal(bodyBytes, entity)
	if err != nil {
		return fmt.Errorf("failed to decode body: %w", err)
	}
	return nil
}
