package main

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.New("error reading file")
	}
	file := strings.ReplaceAll(string(data), "\r\n", "\n")
	splitfile := strings.Split(file, "\n")
	banner := make(map[rune][]string)

	for i := 32; i < 127; i++ {
		char := rune(i)
		start := (i - 32) * 9
		if start+9 > len(splitfile) {
			return nil, errors.New("invalid")

		}
		completeLine := splitfile[start+1 : start+9]
		banner[char] = completeLine
	}
	return banner, nil
}
