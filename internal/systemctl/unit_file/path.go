package unit_file

func Path(name string) string {
	return "/etc/systemd/system/" + name + ".service"
}
