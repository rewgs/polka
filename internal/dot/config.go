package dot

// Config defines the structure of a polka.json file.
type Config struct {
	Name string `json:"name"`

	// TODO: I don't love using `any` here. Tighten up using e.g. the script type constraint below.
	// Will have to do so via a function, though, as structs don't allow type constraints as the type.
	Scripts map[string]any `json:"scripts"`
}

// script defines the structure of the script key in a polka.json file.
type script interface {
	string | map[string]string
}
