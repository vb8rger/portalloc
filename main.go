package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("portalloc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	rangeSpec := fs.String("range", "9000-9100", "inclusive port range, for example 9000-9100")
	lease := fs.Duration("lease", 60*time.Second, "reservation lifetime, for example 60s")
	statePath := fs.String("state", ".portalloc.json", "path to the JSON reservation file")
	release := fs.Int("release", 0, "release a previously reserved port")
	list := fs.Bool("list", false, "print active reservations and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	min, max, err := ParseRange(*rangeSpec)
	if err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		return 2
	}
	alloc, err := NewAllocator(*statePath, min, max, *lease)
	if err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		return 2
	}
	if *list {
		reservations, err := alloc.List()
		if err != nil {
			fmt.Fprintln(os.Stderr, "portalloc:", err)
			return 1
		}
		fmt.Printf("%-6s %s\n", "PORT", "EXPIRES")
		for _, r := range reservations {
			fmt.Printf("%-6d %s\n", r.Port, r.ExpiresAt.Format(time.RFC3339))
		}
		return 0
	}
	if *release != 0 {
		if err := alloc.Release(*release); err != nil {
			fmt.Fprintln(os.Stderr, "portalloc:", err)
			return 1
		}
		fmt.Printf("released %d\n", *release)
		return 0
	}
	r, err := alloc.Allocate()
	if err != nil {
		fmt.Fprintln(os.Stderr, "portalloc:", err)
		return 1
	}
	fmt.Printf("port=%d expires=%s\n", r.Port, r.ExpiresAt.Format(time.RFC3339))
	return 0
}
