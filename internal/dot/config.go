package dot

// Config represents a Dot's dot.json config file.
type Config struct {
	Path string
	Data *configData
}

// configData defines the structure of a polka.json file.
type configData struct {
	Name    string  `json:"name"`
	Exe     string  `json:"exe"`
	Scripts scripts `json:"scripts"`
}

// scripts defines the structure of the "scripts" key in a polka.json file.
type scripts struct {
	// TODO: I don't love using `any` here. Tighten up using e.g. the script type constraint below.
	// Will have to do so via a function, though, as structs don't allow type constraints as the type.
	// Setup map[string]any
}

// script defines the structure of the script key in a polka.json file.
// type script interface {
// 	string | map[string]string
// }
