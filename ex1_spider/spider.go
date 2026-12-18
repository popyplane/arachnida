package main

import (
	"fmt"
	"flag"
	"os"
	"net/http"
	"golang.org/x/net/html"
)

func visit(n *html.Node) {
	if n.Type == html.ElementNode && n.Data == "img" {
		for _, v := range n.Attr {
			if v.Key == "src" { fmt.Println(v.Val) }
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling { visit(c) }
}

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

	resp, err := http.Get(rest[0])
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
	
	if resp.StatusCode >= 400 {
		fmt.Println(resp.StatusCode)
		resp.Body.Close()
		os.Exit(1)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}

	visit(doc)

	fmt.Println(*recursive, *depthLevel, *path, rest, resp.StatusCode)
}