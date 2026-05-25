package justfile

type Justfile struct {
	Vars         map[string]string
	Commands     map[string]string
	Dependencies map[string][]string
	Comments     map[string][]string
	Imports      []string
}

func NewJustfile() *Justfile {
	return &Justfile{
		Vars:         make(map[string]string),
		Commands:     make(map[string]string),
		Dependencies: make(map[string][]string),
		Comments:     make(map[string][]string),
		Imports:      []string{},
	}
}
