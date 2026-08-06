package models4togd

import (
	"crypto/sha256"
	"fmt"
)

func schedulingCommandKey(commandID string) string {
	sum := sha256.Sum256([]byte(commandID))
	return fmt.Sprintf("cmd-%x", sum[:16])
}
