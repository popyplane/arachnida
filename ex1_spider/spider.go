package main

import (
	"fmt"
	"flag"
	"os"
)

func main() {
	lWasSet := false
	recursive := flag.Bool("r", false, "recusive mode")
	depthLevel := flag.Int("l", 5, "depth level")
	path := flag.String("p", "./data/", "download path")

	lAllowed := func(fl *flag.Flag) {
		if fl.Name == "l" { lWasSet = true }
	}

	flag.Parse()
	flag.Visit(lAllowed)

	if !*recursive && lWasSet {
		fmt.Println(
			"Set recursive mode (-r) on to specify the depth level.\n",
			"\tex: ./spider -r -l 3 yuotube.com\n",	
		)
		os.Exit(1)
	}

	rest := flag.Args()

	if len(rest) != 1 {
		if len(rest) == 0 {
			fmt.Println(
				"Please specify an URL\n",
				"\tex : ./spider fakebook.com\n",
			)
		}
		if len(rest) > 1 {
			fmt.Println(
				"Only one URL is handled\n",
				"\tex : ./spider fakebook.com\n",
			)
		}
		os.Exit(1)
	}

	fmt.Println(*recursive, *depthLevel, *path, rest)
}