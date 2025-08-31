package config

import (
	"errors"
	"flag"
)

// Config содержит все флаги командной строки и аргументы для wb-grep
type Config struct {
	After       int
	Before      int
	Context     int
	CountOnly   bool
	IgnoreCase  bool
	InvertMatch bool
	Fixed       bool
	LineNum     bool
	Pattern     string
	File        string
}

// ParseFlags разбирает аргументы командной строки и возвращает структуру Config
func ParseFlags() (Config, error) {
	var cfg Config

	flag.IntVar(&cfg.After, "A", 0, "N строк после совпадения")
	flag.IntVar(&cfg.Before, "B", 0, "N строк до совпадения")
	flag.IntVar(&cfg.Context, "C", 0, "N строк вокруг совпадения")
	flag.BoolVar(&cfg.CountOnly, "c", false, "выводить только количество совпадений")
	flag.BoolVar(&cfg.IgnoreCase, "i", false, "игнорировать регистр")
	flag.BoolVar(&cfg.InvertMatch, "v", false, "инвертировать совпадение")
	flag.BoolVar(&cfg.Fixed, "F", false, "фиксированная строка (без regexp)")
	flag.BoolVar(&cfg.LineNum, "n", false, "выводить номера строк")

	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		return cfg, errors.New("не указан шаблон")
	}

	cfg.Pattern = args[0]
	if len(args) > 1 {
		cfg.File = args[1]
	}

	if cfg.Context > 0 {
		cfg.Before = cfg.Context
		cfg.After = cfg.Context
	}

	return cfg, nil
}
