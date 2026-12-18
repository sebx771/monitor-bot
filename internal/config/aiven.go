package config

type AivenConfig struct {
	enabled bool
	tokens  []string
}

func NewAivenConfig() (*AivenConfig, error) {
	config := &AivenConfig{}

	isEnabled, err := GetEnabledVar("AIVEN_ENABLED")
	if err != nil {
		return nil, err
	}

	config.enabled = isEnabled

	if !isEnabled {
		return config, nil
	}

	if err := config.LoadAivenCredentials(); err != nil {
		return nil, err
	}

	return config, nil
}

func (a *AivenConfig) LoadAivenCredentials() error {
	tokens, err := LoadIndexedTokens("AIVEN_TOKEN")
	if err != nil {
		return err
	}

	a.tokens = tokens

	return nil
}

func (a *AivenConfig) IsEnabled() bool {
	return a.enabled
}

func (a *AivenConfig) GetTokens() []string {
	return a.tokens
}
