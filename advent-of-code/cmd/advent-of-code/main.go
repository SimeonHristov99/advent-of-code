package main

import (
	"flag"
	"fmt"
	"os"
)

func parseArgs(args []string) (int, int, error) {
	fs := flag.NewFlagSet("advent-of-code", flag.ContinueOnError)

	year := fs.Int("year", 0, "Year of AoC")
	day := fs.Int("day", 0, "Day of AoC")

	if err := fs.Parse(args); err != nil {
		return 0, 0, err
	}

	return *year, *day, nil
}

func main() {
	year, _, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Executing year=%d\n", year)
	}
}
