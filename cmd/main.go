package main

import (
	"flag"
	"log"
	"os"
)

func fullEncode(filename string) {
	b, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal("could not read file", err)
	}
	log.Println(string(b))
}

func partialEncode(filename string) {

}

func main() {
	full := flag.Bool("full", false, "Run in fullی encoding mode")
	partial := flag.Bool("partial", false, "Run in partially encoding mode")
	filename := flag.String("file", "", "File to encode")
	flag.Parse()

	if *filename == "" {
		log.Fatal("You must specify a file to encode")
	}
	if *full && *partial {
		log.Fatal("cannot use both full encoding and partially encoding mode")
	}
	if !*full && !*partial {
		log.Fatal("must specify either full or partial mode")
	}

	if *full {
		fullEncode(*filename)
	} else if *partial {
		partialEncode(*filename)
	}
}
