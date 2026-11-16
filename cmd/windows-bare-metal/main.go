package main

import (
	"fmt"
	"os"

	"git.friedmicro-lab.org/Homelab_Infra_Public/os-remote-control/internal/osctl"
)

func main() {
	if err := osctl.WindowsBareMetal(); err != nil {
		fmt.Fprintln(os.Stderr, "window-bare-metal:", err)
		os.Exit(1)
	}
}
