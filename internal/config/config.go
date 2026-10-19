package config

type Config struct {
	Preset      string `json:"preset"`
	SkipMissing bool   `json:"skip-missing"`
	Recursive   bool   `json:"recursive"`
}
