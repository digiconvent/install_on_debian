package binary

type Binary struct {
	name string
}

func New(name string) Binary {
	return Binary{name: name}
}
