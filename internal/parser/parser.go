package parser

import (
	"fmt"
	"github.com/kstsm/wb-grep/internal/config"
	"regexp"
	"strings"
)

// ProcessLines применяет фильтрацию к строкам на основе заданного шаблона и конфигурации
func ProcessLines(lines []string, cfg config.Config) []string {
	var result []string
	marked := make(map[int]bool)
	matches := make([]int, 0)

	var re *regexp.Regexp
	var err error

	if !cfg.Fixed {
		flags := ""
		if cfg.IgnoreCase {
			flags = "(?i)"
		}
		re, err = regexp.Compile(flags + cfg.Pattern)
		if err != nil {
			return []string{fmt.Sprintf("ошибка компиляции regexp: %v", err)}
		}
	}

	matchCount := 0
	patternToUse := cfg.Pattern
	if cfg.Fixed && cfg.IgnoreCase {
		patternToUse = strings.ToLower(cfg.Pattern)
	}

	for i, line := range lines {
		lineToCheck := line
		if cfg.Fixed && cfg.IgnoreCase {
			lineToCheck = strings.ToLower(line)
		}

		var matched bool
		if cfg.Fixed {
			matched = strings.Contains(lineToCheck, patternToUse)
		} else {
			matched = re.MatchString(lineToCheck)
		}

		if cfg.InvertMatch {
			matched = !matched
		}

		if matched {
			matchCount++
			matches = append(matches, i)
			start := max(0, i-cfg.Before)
			end := min(len(lines)-1, i+cfg.After)
			for j := start; j <= end; j++ {
				marked[j] = true
			}
		}
	}

	if cfg.CountOnly {
		return []string{fmt.Sprintf("%d", matchCount)}
	}

	lastPrinted := -1
	for i := 0; i < len(lines); i++ {
		if marked[i] {
			if lastPrinted != -1 && i > lastPrinted+1 && (cfg.After > 0 || cfg.Before > 0 || cfg.Context > 0) {
				result = append(result, "--")
			}

			if cfg.LineNum {
				result = append(result, fmt.Sprintf("%d:%s", i+1, lines[i]))
			} else {
				result = append(result, lines[i])
			}
			lastPrinted = i
		}
	}

	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
