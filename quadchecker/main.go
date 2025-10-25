package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func quadA(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if (i == 0 || i == y-1) && (j == 0 || j == x-1) {
				result.WriteByte('o')
			} else if i == 0 || i == y-1 {
				result.WriteByte('-')
			} else if j == 0 || j == x-1 {
				result.WriteByte('|')
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func quadB(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				result.WriteByte('o')
			} else if i == 0 && j == x-1 {
				result.WriteByte('o')
			} else if i == y-1 && j == 0 {
				result.WriteByte('o')
			} else if i == y-1 && j == x-1 {
				result.WriteByte('o')
			} else if i == 0 || i == y-1 {
				result.WriteByte('-')
			} else if j == 0 || j == x-1 {
				result.WriteByte('|')
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func quadC(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if (i == 0 && j == 0) || (i == 0 && j == x-1) || (i == y-1 && j == 0) || (i == y-1 && j == x-1) {
				result.WriteByte('A')
			} else if i == 0 || i == y-1 {
				result.WriteByte('B')
			} else if j == 0 || j == x-1 {
				result.WriteByte('C')
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func quadD(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				result.WriteByte('A')
			} else if i == 0 && j == x-1 {
				result.WriteByte('C')
			} else if i == y-1 && j == 0 {
				result.WriteByte('C')
			} else if i == y-1 && j == x-1 {
				result.WriteByte('A')
			} else if i == 0 || i == y-1 {
				result.WriteByte('B')
			} else if j == 0 || j == x-1 {
				result.WriteByte('B')
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func quadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				result.WriteByte('A')
			} else if i == 0 && j == x-1 {
				result.WriteByte('C')
			} else if i == y-1 && j == 0 {
				result.WriteByte('C')
			} else if i == y-1 && j == x-1 {
				result.WriteByte('A')
			} else if i == 0 || i == y-1 {
				result.WriteByte('B')
			} else if j == 0 || j == x-1 {
				result.WriteByte('B')
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteByte('\n')
	}
	return result.String()
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var input strings.Builder

	for scanner.Scan() {
		input.WriteString(scanner.Text())
		input.WriteByte('\n')
	}

	inputStr := input.String()
	if inputStr == "" {
		fmt.Println("Not a quad function")
		return
	}

	lines := strings.Split(strings.TrimSuffix(inputStr, "\n"), "\n")
	if len(lines) == 0 || lines[0] == "" {
		fmt.Println("Not a quad function")
		return
	}

	y := len(lines)
	x := len(lines[0])

	// Check all lines have same length
	for _, line := range lines {
		if len(line) != x {
			fmt.Println("Not a quad function")
			return
		}
	}

	matches := []string{}

	quads := map[string]func(int, int) string{
		"quadA": quadA,
		"quadB": quadB,
		"quadC": quadC,
		"quadD": quadD,
		"quadE": quadE,
	}

	for name, quadFunc := range quads {
		generated := quadFunc(x, y)
		if generated == inputStr {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", name, x, y))
		}
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		// Sort matches alphabetically
		sortedMatches := make([]string, 0)
		for _, name := range []string{"quadA", "quadB", "quadC", "quadD", "quadE"} {
			for _, match := range matches {
				if strings.Contains(match, name) {
					sortedMatches = append(sortedMatches, match)
				}
			}
		}
		fmt.Println(strings.Join(sortedMatches, " || "))
	}
}
