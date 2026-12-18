package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetEnabledVar(name string) (bool, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return false, nil
	}

	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf(
			"the %s variable must be a boolean (true/false), received %q",
			name,
			value,
		)
	}

	return enabled, nil
}

// LoadIndexedTokens loads tokens from <prefix>_1, <prefix>_2, ... with fallback to <prefix>.
func LoadIndexedTokens(prefix string) ([]string, error) {
	var tokens []string

	for i := 1; ; i++ {
		token := strings.TrimSpace(os.Getenv(fmt.Sprintf("%s_%d", prefix, i)))
		if token == "" {
			break
		}
		tokens = append(tokens, token)
	}

	if len(tokens) == 0 {
		if token := strings.TrimSpace(os.Getenv(prefix)); token != "" {
			tokens = append(tokens, token)
		}
	}

	if len(tokens) == 0 {
		return nil, fmt.Errorf("at least one %s is required", prefix)
	}

	return tokens, nil
}
