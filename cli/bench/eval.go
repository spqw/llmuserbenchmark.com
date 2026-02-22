package bench

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// exactNumber checks if the response contains the expected number.
func exactNumber(expected int) EvalFunc {
	return func(response string) float64 {
		target := fmt.Sprintf("%d", expected)
		// Extract numbers from response
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(target) + `\b`)
		if re.MatchString(response) {
			return 100.0
		}
		// Try finding any number in the response
		numRe := regexp.MustCompile(`-?\d+\.?\d*`)
		matches := numRe.FindAllString(response, -1)
		for _, m := range matches {
			if m == target {
				return 100.0
			}
		}
		return 0.0
	}
}

// containsAny checks if the response contains any of the given substrings (case-insensitive).
func containsAny(substrs ...string) EvalFunc {
	return func(response string) float64 {
		lower := strings.ToLower(response)
		for _, s := range substrs {
			if strings.Contains(lower, strings.ToLower(s)) {
				return 100.0
			}
		}
		return 0.0
	}
}

// containsAll checks if the response contains all given substrings (case-insensitive).
func containsAll(substrs ...string) EvalFunc {
	return func(response string) float64 {
		lower := strings.ToLower(response)
		found := 0
		for _, s := range substrs {
			if strings.Contains(lower, strings.ToLower(s)) {
				found++
			}
		}
		return float64(found) / float64(len(substrs)) * 100.0
	}
}

// hasExactItemCount checks that the response has exactly n numbered or bulleted items.
func hasExactItemCount(n int) EvalFunc {
	return func(response string) float64 {
		lines := nonEmptyLines(response)
		// Count lines that start with a number, bullet, or dash
		count := 0
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if len(trimmed) == 0 {
				continue
			}
			if matched, _ := regexp.MatchString(`^(\d+[\.\)]\s|[-*]\s)`, trimmed); matched {
				count++
			} else if len(lines) <= n+1 {
				// If few lines, count all non-empty lines
				count++
			}
		}
		if count == n {
			return 100.0
		}
		if count > 0 {
			return 50.0
		}
		return 0.0
	}
}

// isValidJSON checks if the response is valid JSON.
func isValidJSON() EvalFunc {
	return func(response string) float64 {
		trimmed := strings.TrimSpace(response)
		// Try to find JSON in the response
		start := strings.Index(trimmed, "{")
		if start == -1 {
			return 0.0
		}
		end := strings.LastIndex(trimmed, "}")
		if end == -1 {
			return 0.0
		}
		candidate := trimmed[start : end+1]
		var js map[string]interface{}
		if json.Unmarshal([]byte(candidate), &js) == nil {
			if _, hasName := js["name"]; hasName {
				if _, hasAge := js["age"]; hasAge {
					return 100.0
				}
			}
			return 50.0
		}
		return 0.0
	}
}

// isValidJSONArray checks for a valid JSON array with exactly n items.
func isValidJSONArray(n int) EvalFunc {
	return func(response string) float64 {
		trimmed := strings.TrimSpace(response)
		start := strings.Index(trimmed, "[")
		end := strings.LastIndex(trimmed, "]")
		if start == -1 || end == -1 {
			return 0.0
		}
		candidate := trimmed[start : end+1]
		var arr []interface{}
		if json.Unmarshal([]byte(candidate), &arr) == nil {
			if len(arr) == n {
				return 100.0
			}
			return 50.0
		}
		return 0.0
	}
}

// hasSentenceCount checks if there are exactly n sentences (ending with period).
func hasSentenceCount(n int) EvalFunc {
	return func(response string) float64 {
		// Count periods that end sentences
		re := regexp.MustCompile(`[.!?](\s|$)`)
		matches := re.FindAllStringIndex(response, -1)
		count := len(matches)
		if count == n {
			return 100.0
		}
		if count > 0 && count <= n+1 {
			return 50.0
		}
		return 0.0
	}
}

// hasLineCount checks if there are exactly n non-empty lines.
func hasLineCount(n int) EvalFunc {
	return func(response string) float64 {
		lines := nonEmptyLines(response)
		if len(lines) == n {
			return 100.0
		}
		if len(lines) > 0 && len(lines) <= n+1 {
			return 50.0
		}
		return 0.0
	}
}

// allLinesUppercase checks that there are exactly n non-empty lines and all are uppercase.
func allLinesUppercase(n int) EvalFunc {
	return func(response string) float64 {
		lines := nonEmptyLines(response)
		if len(lines) != n {
			if len(lines) > 0 {
				return 25.0
			}
			return 0.0
		}
		allUpper := true
		for _, line := range lines {
			for _, r := range line {
				if unicode.IsLetter(r) && !unicode.IsUpper(r) {
					allUpper = false
					break
				}
			}
		}
		if allUpper {
			return 100.0
		}
		return 50.0
	}
}

// isUnderWordCount checks response is under n words.
func isUnderWordCount(n int) EvalFunc {
	return func(response string) float64 {
		words := strings.Fields(response)
		if len(words) <= n && len(words) > 0 {
			return 100.0
		}
		if len(words) <= n*2 {
			return 50.0
		}
		return 25.0
	}
}

// hasBulletCount checks for exactly n bullet points.
func hasBulletCount(n int) EvalFunc {
	return func(response string) float64 {
		re := regexp.MustCompile(`(?m)^[\s]*[-*•]\s`)
		matches := re.FindAllStringIndex(response, -1)
		if len(matches) == n {
			return 100.0
		}
		if len(matches) > 0 {
			return 50.0
		}
		return 0.0
	}
}

func nonEmptyLines(s string) []string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	result := []string{}
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			result = append(result, strings.TrimSpace(l))
		}
	}
	return result
}
