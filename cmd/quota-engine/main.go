package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	selfCheck := flag.Bool("self-check", false, "run offline self-check")
	flag.Parse()

	if *selfCheck {
		if err := runSelfCheck(); err != nil {
			fmt.Fprintf(os.Stderr, "self-check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("self-check passed")
		return
	}

	fmt.Println("quota engine started, use --self-check to verify")
}
