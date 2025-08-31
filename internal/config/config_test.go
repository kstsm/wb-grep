package config

import (
	"flag"
	"os"
	"testing"
)

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{
			name: "базовый тест с шаблоном",
			args: []string{"pattern"},
			want: Config{
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "шаблон и файл",
			args: []string{"pattern", "file.txt"},
			want: Config{
				Pattern: "pattern",
				File:    "file.txt",
			},
			wantErr: false,
		},
		{
			name:    "без шаблона",
			args:    []string{},
			wantErr: true,
		},
		{
			name: "флаг -A",
			args: []string{"-A", "3", "pattern"},
			want: Config{
				After:   3,
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -B",
			args: []string{"-B", "2", "pattern"},
			want: Config{
				Before:  2,
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -C",
			args: []string{"-C", "5", "pattern"},
			want: Config{
				After:   5,
				Before:  5,
				Context: 5,
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -c",
			args: []string{"-c", "pattern"},
			want: Config{
				CountOnly: true,
				Pattern:   "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -i",
			args: []string{"-i", "pattern"},
			want: Config{
				IgnoreCase: true,
				Pattern:    "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -v",
			args: []string{"-v", "pattern"},
			want: Config{
				InvertMatch: true,
				Pattern:     "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -F",
			args: []string{"-F", "pattern"},
			want: Config{
				Fixed:   true,
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "флаг -n",
			args: []string{"-n", "pattern"},
			want: Config{
				LineNum: true,
				Pattern: "pattern",
			},
			wantErr: false,
		},
		{
			name: "комбинация флагов",
			args: []string{"-A", "2", "-B", "1", "-i", "-n", "pattern", "file.txt"},
			want: Config{
				After:      2,
				Before:     1,
				IgnoreCase: true,
				LineNum:    true,
				Pattern:    "pattern",
				File:       "file.txt",
			},
			wantErr: false,
		},
		{
			name: "флаг -C переопределяет -A и -B",
			args: []string{"-A", "1", "-B", "2", "-C", "3", "pattern"},
			want: Config{
				After:   3,
				Before:  3,
				Context: 3,
				Pattern: "pattern",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldArgs := os.Args
			defer func() { os.Args = oldArgs }()

			os.Args = append([]string{"wb-grep"}, tt.args...)

			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			got, err := ParseFlags()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseFlags() ошибка = %v, ожидалась ошибка = %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if got.After != tt.want.After {
				t.Errorf("ParseFlags() After = %v, ожидалось %v", got.After, tt.want.After)
			}
			if got.Before != tt.want.Before {
				t.Errorf("ParseFlags() Before = %v, ожидалось %v", got.Before, tt.want.Before)
			}
			if got.Context != tt.want.Context {
				t.Errorf("ParseFlags() Context = %v, ожидалось %v", got.Context, tt.want.Context)
			}
			if got.CountOnly != tt.want.CountOnly {
				t.Errorf("ParseFlags() CountOnly = %v, ожидалось %v", got.CountOnly, tt.want.CountOnly)
			}
			if got.IgnoreCase != tt.want.IgnoreCase {
				t.Errorf("ParseFlags() IgnoreCase = %v, ожидалось %v", got.IgnoreCase, tt.want.IgnoreCase)
			}
			if got.InvertMatch != tt.want.InvertMatch {
				t.Errorf("ParseFlags() InvertMatch = %v, ожидалось %v", got.InvertMatch, tt.want.InvertMatch)
			}
			if got.Fixed != tt.want.Fixed {
				t.Errorf("ParseFlags() Fixed = %v, ожидалось %v", got.Fixed, tt.want.Fixed)
			}
			if got.LineNum != tt.want.LineNum {
				t.Errorf("ParseFlags() LineNum = %v, ожидалось %v", got.LineNum, tt.want.LineNum)
			}
			if got.Pattern != tt.want.Pattern {
				t.Errorf("ParseFlags() Pattern = %v, ожидалось %v", got.Pattern, tt.want.Pattern)
			}
			if got.File != tt.want.File {
				t.Errorf("ParseFlags() File = %v, ожидалось %v", got.File, tt.want.File)
			}
		})
	}
}

func TestParseFlagsWithoutPattern(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"wb-grep"}

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	_, err := ParseFlags()
	if err == nil {
		t.Errorf("ParseFlags() должен возвращать ошибку, если шаблон не указан")
	}
}
