package dot

type interpreter struct {
	Ext  string
	Name string
	Path string
}

func (i *interpreter) GetPath() string {
}

func newInterpreter(setupFile string) *interpreter {
}
