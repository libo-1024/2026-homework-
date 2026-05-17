package calculator

import (
	"regexp"
	"strconv"
	"strings"
)

func ParseExpression(expr string) (int, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, nil
	}

	opPattern := regexp.MustCompile(`([+\-*])`)
	matches := opPattern.FindAllStringIndex(expr, -1)

	if len(matches) == 0 {
		return strconv.Atoi(expr)
	}

	lastOpIndex := matches[len(matches)-1]
	op := string(expr[lastOpIndex[0]])
	left := expr[:lastOpIndex[0]]
	right := expr[lastOpIndex[1]:]

	leftVal, err := strconv.Atoi(left)
	if err != nil {
		return 0, err
	}

	rightVal, err := strconv.Atoi(right)
	if err != nil {
		return 0, err
	}

	switch op {
	case "+":
		return leftVal + rightVal, nil
	case "-":
		return leftVal - rightVal, nil
	case "*":
		return leftVal * rightVal, nil
	default:
		return 0, nil
	}
}

func CalculateFileContent(content string) ([]string, []int) {
	lines := strings.Split(content, "\n")
	var results []string
	var values []int

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		result, err := ParseExpression(line)
		if err == nil {
			results = append(results, strconv.Itoa(result))
			values = append(values, result)
		}
	}

	return results, values
}

func SumValues(values []int) int {
	sum := 0
	for _, v := range values {
		sum += v
	}
	return sum
}