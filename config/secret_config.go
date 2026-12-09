package config

// Secret special type for storing secrets.
type Secret string

// MarshalYAML implements the yaml.Marshaler interface for Secrets.
func (s Secret) MarshalYAML() (any, error) {
	if s != "" {
		return "<secret>", nil
	}
	return nil, nil
}

// String implements the fmt.Stringer interface for Secrets, so they are not printed in clear text in logs or errors.
func (s Secret) String() string {
	if s != "" {
		return "<secret>"
	}
	return ""
}
