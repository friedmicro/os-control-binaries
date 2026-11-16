package main

import (
	"fmt"
	"os"
	"sync"

	"git.friedmicro-lab.org/Homelab_Infra_Public/os-remote-control/internal/osctl"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go baseStateToggle(&wg)
	wg.Wait()

	if err := osctl.ShutdownThickClient(); err != nil {
		fmt.Fprintln(os.Stderr, "exit-vr:", err)
		os.Exit(1)
	}
}

func baseStateToggle(wg *sync.WaitGroup) {
	if err := osctl.Webhook(osctl.WebhookVR); err != nil {
		fmt.Fprintln(os.Stderr, "exit-vr: webhook:", err)
	}
	defer wg.Done()
}
