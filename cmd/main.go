package main

import (
	"flag"

	"github.com/greencoda/sample-news-site-generator/internal/app"
)

var (
	configFilePath = new(string)
	appSelector    = app.NewAppSelector(configFilePath)
	appName        = appSelector.Flag("a")
)

func main() {
	flag.StringVar(configFilePath, "c", "config.yaml", "path to config file")
	flag.Parse()

	if err := appSelector.Start(*appName); err != nil {
		panic(err)
	}
}
