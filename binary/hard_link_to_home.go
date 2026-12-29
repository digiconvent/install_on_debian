package binary

import "os"

func (b Binary) HardLinkToHome() error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	return hardLink(source, Path(b.name))
}
