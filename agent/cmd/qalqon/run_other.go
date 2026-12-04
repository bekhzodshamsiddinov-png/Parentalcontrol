//go:build !windows

package main

import "fmt"

func run(cmd string, args []string) error {
	switch cmd {
	case "dev":
		return runDev(args)
	case "version":
		fmt.Println("Qalqon", Version)
		return nil
	}
	return fmt.Errorf("bu tizimda faqat 'dev' rejimi mavjud")
}

func exitWait() {}
