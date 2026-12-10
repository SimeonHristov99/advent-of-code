package main

import (
	"flag"
	"fmt"
	"os"
)

func parseArgs(args []string) (int, int, string, error) {
	fs := flag.NewFlagSet("advent-of-code", flag.ContinueOnError)

	year := fs.Int("year", 0, "Year of AoC")
	day := fs.Int("day", 0, "Day of AoC")
	input := fs.String("input", "", "Path to input file to be used for calculations")

	if err := fs.Parse(args); err != nil {
		return 0, 0, "", err
	}

	return *year, *day, *input, nil
}

func main() {
	year, _, _, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Executing year=%d\n", year)
	}
}
