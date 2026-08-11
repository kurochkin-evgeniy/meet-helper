package main

import (
	"meet-helper/internal/adapters/cli"
	"meet-helper/internal/config"
)

func main() {
	cfg := config.MustLoad()
	c := cli.NewClient(cfg)
	cli.Execute(c)
}
