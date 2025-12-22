package config

type Jwt struct {
	Expires int    `yaml:"expiresAt"`
	Issuer  string `yaml:"issuer"`
	Key     string `yaml:"key"`
}
