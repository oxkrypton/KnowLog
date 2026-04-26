package wrapper

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func readAgentBinaryFromEnvFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s not found; set %s in %s first", path, agentBinKey, path)
		}
		return "", fmt.Errorf("read %s failed: %v", path, err)
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != agentBinKey {
			continue
		}

		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if value == "" {
			return "", fmt.Errorf("%s is empty in %s", agentBinKey, path)
		}

		return value, nil
	}

	return "", fmt.Errorf("%s is not set in %s", agentBinKey, path)
}
