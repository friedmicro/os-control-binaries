package main

import (
	"fmt"
	"os"

	"git.friedmicro-lab.org/Homelab_Infra_Public/os-remote-control/internal/osctl"
)

func main() {
	if err := osctl.ExitWindowsBareMetal(); err != nil {
		fmt.Fprintln(os.Stderr, "window-bare-metal-exit:", err)
		os.Exit(1)
	}
}
