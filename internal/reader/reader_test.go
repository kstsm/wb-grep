package reader

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestReadLinesFromFile(t *testing.T) {
	content := "первая строка\nвторая строка\nтретья строка\n"
	tmpfile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	lines, err := ReadLines(tmpfile.Name())
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	expected := []string{"первая строка", "вторая строка", "третья строка"}
	if len(lines) != len(expected) {
		t.Errorf("ReadLines() вернула %d строк, ожидалось %d", len(lines), len(expected))
		return
	}

	for i, line := range lines {
		if line != expected[i] {
			t.Errorf("ReadLines()[%d] = %v, ожидалось %v", i, line, expected[i])
		}
	}
}

func TestReadLinesEmptyFile(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	lines, err := ReadLines(tmpfile.Name())
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	if len(lines) != 0 {
		t.Errorf("ReadLines() вернула %d строк для пустого файла, ожидалось 0", len(lines))
	}
}

func TestReadLinesFileWithEmptyLines(t *testing.T) {
	content := "первая строка\n\nтретья строка\n\n"
	tmpfile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	lines, err := ReadLines(tmpfile.Name())
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	expected := []string{"первая строка", "", "третья строка", ""}
	if len(lines) != len(expected) {
		t.Errorf("ReadLines() вернула %d строк, ожидалось %d", len(lines), len(expected))
		return
	}

	for i, line := range lines {
		if line != expected[i] {
			t.Errorf("ReadLines()[%d] = %v, ожидалось %v", i, line, expected[i])
		}
	}
}

func TestReadLinesFileWithSpecialCharacters(t *testing.T) {
	content := "строка с кириллицей\nстрока с символами: !@#$%^&*()\nстрока с табуляцией\tи переносом\n"
	tmpfile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	lines, err := ReadLines(tmpfile.Name())
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	expected := []string{
		"строка с кириллицей",
		"строка с символами: !@#$%^&*()",
		"строка с табуляцией\tи переносом",
	}
	if len(lines) != len(expected) {
		t.Errorf("ReadLines() вернула %d строк, ожидалось %d", len(lines), len(expected))
		return
	}

	for i, line := range lines {
		if line != expected[i] {
			t.Errorf("ReadLines()[%d] = %v, ожидалось %v", i, line, expected[i])
		}
	}
}

func TestReadLinesNonexistentFile(t *testing.T) {
	_, err := ReadLines("nonexistent_file.txt")
	if err == nil {
		t.Errorf("ReadLines() должна вернуть ошибку для несуществующего файла")
	}
}

func TestReadLinesFromStdin(t *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	content := "stdin строка 1\nstdin строка 2\nstdin строка 3\n"
	tmpfile, err := os.CreateTemp("", "stdin")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = file
	defer file.Close()

	lines, err := ReadLines("")
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	expected := []string{"stdin строка 1", "stdin строка 2", "stdin строка 3"}
	if len(lines) != len(expected) {
		t.Errorf("ReadLines() вернула %d строк, ожидалось %d", len(lines), len(expected))
		return
	}

	for i, line := range lines {
		if line != expected[i] {
			t.Errorf("ReadLines()[%d] = %v, ожидалось %v", i, line, expected[i])
		}
	}
}

func TestReadLinesLargeFile(t *testing.T) {
	lines := make([]string, 1000)
	for i := range lines {
		lines[i] = fmt.Sprintf("строка номер %d", i+1)
	}
	content := strings.Join(lines, "\n") + "\n"

	tmpfile, err := os.CreateTemp("", "large_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	result, err := ReadLines(tmpfile.Name())
	if err != nil {
		t.Errorf("Ошибка при вызове ReadLines(): %v", err)
		return
	}

	if len(result) != len(lines) {
		t.Errorf("ReadLines() вернула %d строк, ожидалось %d", len(result), len(lines))
		return
	}

	for i := 0; i < 10; i++ {
		if result[i] != lines[i] {
			t.Errorf("ReadLines()[%d] = %v, ожидалось %v", i, result[i], lines[i])
		}
	}
}
