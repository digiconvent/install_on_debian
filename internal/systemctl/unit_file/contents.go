package unit_file

import (
	"os"

	"github.com/digiconvent/install_on_debian/binary"
)

func Contents(name string) (string, error) {
	if _, err := os.Stat(binary.Path(name)); err != nil {
		return "", err
	}
	return `[Unit]
Description=` + name + `
After=network.target

[Service]
Type=simple
ExecStart=` + binary.Path(name) + ` --mode=serve
Restart=always
RestartSec=5
User=` + name + `
Group=` + name + `
StandardOutput=journal
StandardError=journal
AmbientCapabilities=CAP_NET_BIND_SERVICE

[Install]
WantedBy=multi-user.target`, nil
}
