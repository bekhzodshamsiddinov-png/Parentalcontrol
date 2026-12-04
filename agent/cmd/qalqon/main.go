// Qalqon — Windows uchun ota-ona nazorati agenti.
package main

import (
	"fmt"
	"os"
)

const Version = "0.1.0"

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
		args = args[1:]
	}
	if err := run(cmd, args); err != nil {
		fmt.Fprintln(os.Stderr, "Xato:", err)
		exitWait()
		os.Exit(1)
	}
}
