package user

import (
	"os"
	"strings"
)

func (a *Account) grantServiceControl() error {
	alias := strings.ToUpper(a.name) + "_EXCEPTIONS"
	commands := "/bin/systemctl daemon-reload, /bin/systemctl * " + a.name + ".service"
	rule := "Cmnd_Alias " + alias + " = " + commands + "\n\n" + a.name + " ALL=(ALL) NOPASSWD: " + alias + "\n"
	return os.WriteFile(a.sudoersFile(), []byte(rule), 0o440)
}
