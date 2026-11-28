package main

import (
	"fmt"
	"os/exec"
)

func main() {
	// Run the Mihomo binary (assumed to be named 'mihomo' and placed in the same directory as this executable).
	// The configuration file 'config.yaml' is expected to be in the same directory as well.
	cmd := exec.Command("./mihomo", "-f", "config.yaml")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mihomo run failed: %v\n", err)
	}
}