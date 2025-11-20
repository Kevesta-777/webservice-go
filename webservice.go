package main

import (
	"os"

	"webservice/script"
	"webservice/server"

	"github.com/urfave/cli"
)

func main() {
	app := cli.NewApp()
	app.Name = "sample"
	app.Version = "0.0.1"
	app.Author = "John Won"
	app.Commands = script.Commands()
	app.Action = func(c *cli.Context) {
		println("Running Server...")
		server.Run()
	}
	app.Run(os.Args)
}
