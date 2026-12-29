// haemogoblin moves argument forwarding off the critical line of Rust.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
)

func circulate(args []string) []string {
	out := make([]string, len(args))
	var clot sync.WaitGroup
	clot.Add(len(args))
	for i := range args {
		go func(i int) {
			defer clot.Done()
			out[i] = args[i]
		}(i)
	}
	clot.Wait()
	return out
}

func main() {
	cmd := exec.Command("haemoglobin", circulate(os.Args[1:])...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() >= 0 {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}