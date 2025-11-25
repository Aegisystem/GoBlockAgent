package commands

import (
	"agent/utils"
	"fmt"
	"strings"
)

type LockInternet struct{}

func (c LockInternet) Execute() (string, error) {

	// 1. Resolver la IP del dominio
	fmt.Println("Llegué")
	out, err := utils.ExecWindows("nslookup plataforma.unibague.edu.co")
	if err != nil {
		return "", fmt.Errorf("error resolviendo dominio: %v", err)
	}

	var ip string
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Address:") {
			parts := strings.Split(line, ":")
			ip = strings.TrimSpace(parts[len(parts)-1])
		}
	}

	if ip == "" {
		return "", fmt.Errorf("no se pudo obtener la IP de plataforma.unibague.edu.co")
	}

	// 2. Bloquear TODO el tráfico saliente
	_, err = utils.ExecWindows(`netsh advfirewall firewall add rule name="BLOCK_ALL_OUTBOUND" dir=out action=block protocol=any remoteip=any`)
	if err != nil {
		return "", fmt.Errorf("error bloqueando internet: %v", err)
	}

	// 3. Permitir solo la IP de la plataforma
	_, err = utils.ExecWindows(fmt.Sprintf(
		`netsh advfirewall firewall add rule name="ALLOW_PLATAFORMA" dir=out action=allow protocol=any remoteip=%s`,
		ip,
	))
	if err != nil {
		return "", fmt.Errorf("error creando excepción: %v", err)
	}

	return "Internet bloqueado excepto plataforma.unibague.edu.co", nil
}

func init() {
	Register("lock_internet", LockInternet{})
}
