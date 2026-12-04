package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"

	"qalqon/internal/agent"
	"qalqon/internal/console"
	"qalqon/internal/store"
)

// runDev — platformasiz rejim: DNS filtr + panel (Linux/macOS da sinash uchun).
func runDev(args []string) error {
	fs := flag.NewFlagSet("dev", flag.ContinueOnError)
	data := fs.String("data", "./qalqon-data", "ma'lumotlar papkasi")
	dns := fs.String("dns", "127.0.0.1:5353", "DNS manzili")
	port := fs.Int("port", 47800, "panel porti")
	pin := fs.String("pin", "", "PIN (birinchi ishga tushirishda)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	a := agent.New(st, &agent.FakePlatform{Sess: &agent.Session{ID: 1, User: "dev"}})
	if *pin != "" {
		if err := a.SetPIN(*pin); err != nil {
			return err
		}
	}
	if err := a.DNS.Listen([]string{*dns}); err != nil {
		return err
	}
	cs := &console.Server{A: a, Port: *port}
	if err := cs.Listen(); err != nil {
		return err
	}
	a.Start()
	log.Printf("DNS: %s  Panel: http://127.0.0.1:%s", *dns, strconv.Itoa(*port))
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
	a.Stop()
	return nil
}
