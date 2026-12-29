package debian

type Binary struct {
	name string
}

func NewBinary(name string) *Binary {
	return &Binary{name: name}
}
