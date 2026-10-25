package polka

type ConfigData struct {
	Presets map[string]preset `json:"presets"`
}

type preset struct {
	Name string
	Apps []string
}
