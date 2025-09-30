package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

type mode int

const (
	modeFull mode = iota
	modePartial
)

type percentEncoder struct {
	w    io.Writer
	mode mode
}

const hexDigits = "0123456789ABCDEF"

// isAlphaNum reports whether b is in [0-9A-Za-z].
func isAlphaNum(b byte) bool {
	return (b >= '0' && b <= '9') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z')
}

// Write encodes p according to the selected mode and writes it to the underlying writer.
// Full mode: percent-encode every byte.
// Partial mode: leave [0-9A-Za-z] as-is; percent-encode everything else.
func (e *percentEncoder) Write(p []byte) (int, error) {
	out := make([]byte, 0, len(p)*3) // worst-case growth

	for _, b := range p {
		if e.mode == modePartial && isAlphaNum(b) {
			out = append(out, b)
			continue
		}
		out = append(out, '%', hexDigits[b>>4], hexDigits[b&0x0F])
	}

	if _, err := e.w.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}

func runEncode(filename string, m mode) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatalf("failed to open %q: %v", filename, err)
	}
	defer f.Close()

	enc := &percentEncoder{w: os.Stdout, mode: m}
	if _, err := io.Copy(enc, f); err != nil {
		log.Fatalf("encoding failed: %v", err)
	}
}

func usage() {
	exe := filepath.Base(os.Args[0])
	fmt.Fprintf(os.Stderr, `Usage: %s -file <path> (-full | -partial)

Options:
  -file string   Input file to encode (required)
  -full          Encode every byte as %%XX
  -partial       Leave [0-9A-Za-z] as-is; encode everything else

Examples:
  %s -file input.txt -full > output.txt
  %s -file input.txt -partial > output.txt
`, exe, exe, exe)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("urlencode: ")

	full := flag.Bool("full", false, "Run in full encoding mode")
	partial := flag.Bool("partial", false, "Run in partial encoding mode")
	filename := flag.String("file", "", "File to encode")
	flag.Usage = usage
	flag.Parse()

	if *filename == "" {
		usage()
		log.Fatal("you must specify a file with -file")
	}
	if *full && *partial {
		usage()
		log.Fatal("cannot use both -full and -partial")
	}
	if !*full && !*partial {
		usage()
		log.Fatal("must specify either -full or -partial")
	}

	m := modeFull
	if *partial {
		m = modePartial
	}
	runEncode(*filename, m)
}
