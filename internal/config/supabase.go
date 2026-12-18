package config

type SupabaseConfig struct {
	Enabled bool
	Tokens  []string
}

func NewSupabaseConfig() (*SupabaseConfig, error) {
	config := &SupabaseConfig{}

	isEnabled, err := GetEnabledVar("SUPABASE_ENABLED")
	if err != nil {
		return nil, err
	}

	config.Enabled = isEnabled

	if !config.Enabled {
		return config, nil
	}

	if err := config.LoadSupabaseCredentials(); err != nil {
		return nil, err
	}

	return config, nil
}

func (s *SupabaseConfig) LoadSupabaseCredentials() error {
	tokens, err := LoadIndexedTokens("SUPABASE_TOKEN")
	if err != nil {
		return err
	}

	s.Tokens = tokens

	return nil
}

func (s *SupabaseConfig) IsEnabled() bool {
	return s.Enabled
}

func (s *SupabaseConfig) GetTokens() []string {
	return s.Tokens
}
