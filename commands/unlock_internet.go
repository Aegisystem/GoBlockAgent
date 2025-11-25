package commands

import (
	"agent/utils"
	"fmt"
)

type UnlockInternet struct{}

func (c UnlockInternet) Execute() (string, error) {

	// 1. Eliminar regla de bloqueo general
	_, err := utils.ExecWindows(`netsh advfirewall firewall delete rule name="BLOCK_ALL_OUTBOUND"`)
	if err != nil {
		return "", fmt.Errorf("error eliminando regla BLOCK_ALL_OUTBOUND: %v", err)
	}

	// 2. Eliminar regla de excepción a plataforma
	_, err = utils.ExecWindows(`netsh advfirewall firewall delete rule name="ALLOW_PLATAFORMA"`)
	if err != nil {
		return "", fmt.Errorf("error eliminando regla ALLOW_PLATAFORMA: %v", err)
	}

	return "Internet desbloqueado — reglas restauradas", nil
}

func init() {
	Register("unlock_internet", UnlockInternet{})
}
