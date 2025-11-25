package main

import (
	"agent/commands"
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	websocket "github.com/gorilla/websocket"
)

const SERVER_URL = "ws://localhost:3000/agent"

type Msg struct {
	Type string `json:"type,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
	Host string `json:"host,omitempty"`
	Cmd  string `json:"cmd,omitempty"`
}

func connect(name, code, host string) {
	for {
		fmt.Println("Intentando conectar al servidor: ", SERVER_URL)

		ws, _, err := websocket.DefaultDialer.Dial(SERVER_URL, nil)
		if err != nil {
			fmt.Println("Error de conexión:", err)
			fmt.Println("Reintentando en 3s...")
			time.Sleep(3 * time.Second)
			continue
		}

		fmt.Println("Conectado al servidor")

		hello := Msg{
			Type: "hello",
			Name: name,
			Code: code,
			Host: host,
		}
		ws.WriteJSON(hello)

		ticker := time.NewTicker(5 * time.Second)
		go func() {
			for range ticker.C {
				ws.WriteJSON(map[string]any{
					"type": "heartbeat",
				})
			}
		}()

		for {
			var msg Msg
			if err := ws.ReadJSON(&msg); err != nil {
				fmt.Println("Conexión perdida:", err)
				break
			}
			switch msg.Type {
			case "cmd":
				fmt.Println("Ejecutando comando:", msg.Cmd)
				cmd, err := commands.Get(msg.Cmd)
				if err != nil {
					ws.WriteJSON(Msg{
						Type: "cmd_result",
						Cmd:  fmt.Sprintf("Comando desconocido: %s", msg.Cmd),
					})
					continue
				}

				output, _ := cmd.Execute()

				fmt.Println("SALIDA DEL COMANDO:\n", output)
			default:
				fmt.Println("Tipo de mensaje desconocido:", msg.Type)
			}
		}

		ws.Close()
		fmt.Println("Reintentando en 3s...")

		time.Sleep(3 * time.Second)
	}
}

func ask(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func askNameAndCode() (string, string) {
	name := ask("Ingrese su nombre: ")
	code := ask("Ingrese su código: ")
	return name, code
}

func getHostName() string {
	host, err := os.Hostname()
	if err != nil {
		return "desconocido"
	}
	return host
}

func main() {
	name, code := askNameAndCode()
	host := getHostName()

	connect(name, code, host)
}
