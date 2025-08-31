package reader

import (
	"bufio"
	"os"
)

// ReadLines читает строки из файла или stdin и возвращает их как слайс строк
func ReadLines(filename string) ([]string, error) {
	var file *os.File
	var err error

	if filename == "" {
		file = os.Stdin
	} else {
		file, err = os.Open(filename)
		if err != nil {
			return nil, err
		}
		defer file.Close()
	}

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}
