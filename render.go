package main

func RenderLine(input string, banner map[rune][]string) []string {
	result := make([]string, 8)
	if input == "" {
		return result
	}
	for _, char := range input {
		for row := 0; row < 8; row++ {
			result[row] += banner[char][row]
		}
	}
	return result
}
