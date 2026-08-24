package main

import "flag"

type config struct {
	Addr string
	Data string
}

func loadConfig() config {
	var cfg config
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:18045", "HTTP listen address")
	flag.StringVar(&cfg.Data, "data", "./data", "file persistence directory")
	flag.Parse()
	return cfg
}
