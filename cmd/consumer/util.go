package main

import (
	"fmt"
	"os"
	"syscall"
)

func SigHandler(sig chan os.Signal, done chan<- struct{}) {
	for {
		signal := <-sig
		if signal == syscall.SIGINT || signal == syscall.SIGTERM {
			close(done)
			break
		}
	}

	fmt.Fprintf(os.Stderr, "signal: exiting...\n")
}

// SDG
