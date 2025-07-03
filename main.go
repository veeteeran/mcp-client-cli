package main

import (
	"fmt"
	"os"

	"github.com/mattn/go-isatty"
	"gopkg.in/yaml.v3"
)

func main() {
	fmt.Println("YAML available:", yaml.Marshal != nil)
	fmt.Println("Terminal detected:", isatty.IsTerminal(os.Stdout.Fd()))
}
