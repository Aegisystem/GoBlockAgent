package commands

import "fmt"

type Command interface {
	Execute() (string, error)
}

var Registry = map[string]Command{}

func Register(name string, cmd Command) {
	Registry[name] = cmd
}

func Get(name string) (Command, error) {
	if cmd, ok := Registry[name]; ok {
		return cmd, nil
	}
	return nil, fmt.Errorf("unknown command: %s", name)
}
