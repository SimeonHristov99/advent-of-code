package main

import (
	"flag"
	"fmt"
	"os"
)

func parseArgs(args []string) (int, error) {
	fs := flag.NewFlagSet("advent-of-code", flag.ContinueOnError)

	year := fs.Int("year", 0, "Year of AoC")

	if err := fs.Parse(args); err != nil {
		return 0, err
	}

	return *year, nil
}

func main() {
	year, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Executing year=%d\n", year)
	}
}
