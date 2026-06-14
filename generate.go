package main

func GenerateInput(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}
	file := SplitLine(input)
	var result string

	for i, char := range file {
		if char == "" {
			if i == len(char) {
				continue
			}
			result += "\n"
			continue

		}
		rend := RenderLine(char, banner)
		for _, Line := range rend {
			result += Line + "\n"
		}
	}
	return result
}
