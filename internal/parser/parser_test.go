package parser

import (
	"github.com/kstsm/wb-grep/internal/config"
	"strings"
	"testing"
)

func TestProcessLines(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		cfg      config.Config
		expected []string
	}{
		{
			name: "базовый поиск",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern: "pattern",
			},
			expected: []string{
				"вторая строка с pattern",
			},
		},
		{
			name: "поиск без учета регистра",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern:    "pattern",
				IgnoreCase: true,
			},
			expected: []string{
				"вторая строка с pattern",
				"четвертая строка с PATTERN",
			},
		},
		{
			name: "инвертированный поиск",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern:     "pattern",
				InvertMatch: true,
			},
			expected: []string{
				"первая строка",
				"третья строка",
				"четвертая строка с PATTERN",
			},
		},
		{
			name: "фиксированная строка",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка с .pattern",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern: "pattern",
				Fixed:   true,
			},
			expected: []string{
				"вторая строка с pattern",
				"третья строка с .pattern",
			},
		},
		{
			name: "номера строк",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern: "pattern",
				LineNum: true,
			},
			expected: []string{
				"2:вторая строка с pattern",
			},
		},
		{
			name: "подсчет совпадений",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка с PATTERN",
			},
			cfg: config.Config{
				Pattern:   "pattern",
				CountOnly: true,
			},
			expected: []string{
				"1",
			},
		},
		{
			name: "контекст после",
			lines: []string{
				"первая строка",
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка",
				"пятая строка с pattern",
				"шестая строка",
			},
			cfg: config.Config{
				Pattern: "pattern",
				After:   2,
			},
			expected: []string{
				"вторая строка с pattern",
				"третья строка",
				"четвертая строка",
				"пятая строка с pattern",
				"шестая строка",
			},
		},
		{
			name: "контекст до",
			lines: []string{
				"первая строка",
				"вторая строка",
				"третья строка с pattern",
				"четвертая строка",
				"пятая строка",
				"шестая строка с pattern",
			},
			cfg: config.Config{
				Pattern: "pattern",
				Before:  2,
			},
			expected: []string{
				"первая строка",
				"вторая строка",
				"третья строка с pattern",
				"четвертая строка",
				"пятая строка",
				"шестая строка с pattern",
			},
		},
		{
			name: "контекст вокруг",
			lines: []string{
				"первая строка",
				"вторая строка",
				"третья строка с pattern",
				"четвертая строка",
				"пятая строка",
				"шестая строка с pattern",
				"седьмая строка",
			},
			cfg: config.Config{
				Pattern: "pattern",
				Context: 1,
			},
			expected: []string{
				"третья строка с pattern",
				"--",
				"шестая строка с pattern",
			},
		},
		{
			name: "пограничный случай - начало файла",
			lines: []string{
				"первая строка с pattern",
				"вторая строка",
				"третья строка",
			},
			cfg: config.Config{
				Pattern: "pattern",
				Before:  3,
			},
			expected: []string{
				"первая строка с pattern",
			},
		},
		{
			name: "пограничный случай - конец файла",
			lines: []string{
				"первая строка",
				"вторая строка",
				"третья строка с pattern",
			},
			cfg: config.Config{
				Pattern: "pattern",
				After:   3,
			},
			expected: []string{
				"третья строка с pattern",
			},
		},
		{
			name: "повторяющиеся совпадения",
			lines: []string{
				"строка с pattern",
				"другая строка с pattern",
				"третья строка с pattern",
			},
			cfg: config.Config{
				Pattern: "pattern",
				After:   1,
			},
			expected: []string{
				"строка с pattern",
				"другая строка с pattern",
				"третья строка с pattern",
			},
		},
		{
			name:  "пустой файл",
			lines: []string{},
			cfg: config.Config{
				Pattern: "pattern",
			},
			expected: []string{},
		},
		{
			name: "нет совпадений",
			lines: []string{
				"первая строка",
				"вторая строка",
				"третья строка",
			},
			cfg: config.Config{
				Pattern: "pattern",
			},
			expected: []string{},
		},
		{
			name: "регулярное выражение",
			lines: []string{
				"строка с 123",
				"строка с abc",
				"строка с 456",
			},
			cfg: config.Config{
				Pattern: `\d+`,
			},
			expected: []string{
				"строка с 123",
				"строка с 456",
			},
		},
		{
			name: "комбинация флагов",
			lines: []string{
				"первая строка",
				"вторая строка с PATTERN",
				"третья строка",
				"четвертая строка с pattern",
			},
			cfg: config.Config{
				Pattern:    "pattern",
				IgnoreCase: true,
				LineNum:    true,
				After:      1,
			},
			expected: []string{
				"2:вторая строка с PATTERN",
				"3:третья строка",
				"4:четвертая строка с pattern",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessLines(tt.lines, tt.cfg)
			if len(result) != len(tt.expected) {
				t.Errorf("ProcessLines() вернул %d строк(и), ожидалось %d", len(result), len(tt.expected))
				return
			}
			for i, line := range result {
				if line != tt.expected[i] {
					t.Errorf("ProcessLines()[%d] = %v, ожидалось %v", i, line, tt.expected[i])
				}
			}
		})
	}
}

func TestProcessLinesInvalidRegex(t *testing.T) {
	lines := []string{"тестовая строка"}
	cfg := config.Config{
		Pattern: `[invalid regex`,
	}

	result := ProcessLines(lines, cfg)
	if len(result) != 1 {
		t.Errorf("ProcessLines() должен вернуть сообщение об ошибке для некорректного регулярного выражения")
		return
	}
	if !strings.Contains(result[0], "ошибка") {
		t.Errorf("ProcessLines() должен вернуть сообщение, содержащее 'ошибка', получено: %v", result[0])
	}
	if !strings.Contains(result[0], "ошибка компиляции regexp") {
		t.Errorf("ProcessLines() должен вернуть сообщение об ошибке компиляции regexp, получено: %v", result[0])
	}
}

func TestMinMax(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int
		minWant int
		maxWant int
	}{
		{"положительные числа", 5, 3, 3, 5},
		{"отрицательные числа", -5, -3, -5, -3},
		{"равные числа", 5, 5, 5, 5},
		{"ноль", 0, 5, 0, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := min(tt.a, tt.b); got != tt.minWant {
				t.Errorf("min(%d, %d) = %d, ожидалось %d", tt.a, tt.b, got, tt.minWant)
			}
			if got := max(tt.a, tt.b); got != tt.maxWant {
				t.Errorf("max(%d, %d) = %d, ожидалось %d", tt.a, tt.b, got, tt.maxWant)
			}
		})
	}
}
