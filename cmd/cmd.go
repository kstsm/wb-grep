package cmd

import (
	"fmt"
	"github.com/kstsm/wb-grep/internal/config"
	"github.com/kstsm/wb-grep/internal/parser"
	"github.com/kstsm/wb-grep/internal/reader"
	"log"
)

// Run Выступает в роли запуска утилиты и выполняет основную функциональность: парсинг флагов, чтение ввода и обработка строк
func Run() {
	cfg, err := config.ParseFlags()
	if err != nil {
		log.Fatalf("ошибка парсинга аргументов: %v", err)
	}

	lines, err := reader.ReadLines(cfg.File)
	if err != nil {
		log.Fatalf("ошибка чтения: %v", err)
	}

	result := parser.ProcessLines(lines, cfg)

	for _, line := range result {
		fmt.Println(line)
	}
}
