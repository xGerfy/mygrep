package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

// Config содержит настройки фильтрации
type Config struct {
	after      int
	before     int
	context    int
	count      bool
	ignoreCase bool
	invert     bool
	fixed      bool
	lineNumber bool
	pattern    string
	filename   string
}

type MatchResult struct {
	line     string
	lineNum  int
	matched  bool
	filename string
}

type Grep struct {
	config *Config
	regex  *regexp.Regexp
}

func NewGrep(config *Config) (*Grep, error) {
	g := &Grep{config: config}

	pattern := config.pattern
	if config.ignoreCase {
		pattern = "(?i)" + pattern
	}

	if config.fixed {
		pattern = regexp.QuoteMeta(pattern)
	}

	var err error
	g.regex, err = regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("ошибка в шаблоне: %v", err)
	}

	return g, nil
}

func (g *Grep) Process(reader io.Reader, filename string) ([]MatchResult, error) {
	var results []MatchResult
	scanner := bufio.NewScanner(reader)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		matched := g.regex.MatchString(line)

		if g.config.invert {
			matched = !matched
		}

		results = append(results, MatchResult{
			line:     line,
			lineNum:  lineNum,
			matched:  matched,
			filename: filename,
		})
	}

	return results, scanner.Err()
}

func (g *Grep) FormatResults(results []MatchResult) []string {
	if g.config.count {
		count := 0
		for _, result := range results {
			if result.matched {
				count++
			}
		}
		return []string{fmt.Sprintf("%d", count)}
	}

	before := g.config.before
	after := g.config.after
	if g.config.context > 0 {
		before = g.config.context
		after = g.config.context
	}

	printLines := make(map[int]bool)
	matchedIndices := []int{}

	for i, result := range results {
		if result.matched {
			matchedIndices = append(matchedIndices, i)
		}
	}

	for _, idx := range matchedIndices {
		start := idx - before
		if start < 0 {
			start = 0
		}
		for i := start; i <= idx; i++ {
			printLines[i] = true
		}

		end := idx + after
		if end >= len(results) {
			end = len(results) - 1
		}
		for i := idx; i <= end; i++ {
			printLines[i] = true
		}
	}

	printIndices := make([]int, 0, len(printLines))
	for idx := range printLines {
		printIndices = append(printIndices, idx)
	}

	for i := 0; i < len(printIndices)-1; i++ {
		for j := i + 1; j < len(printIndices); j++ {
			if printIndices[i] > printIndices[j] {
				printIndices[i], printIndices[j] = printIndices[j], printIndices[i]
			}
		}
	}

	var output []string
	lastPrinted := -1

	for _, idx := range printIndices {
		result := results[idx]

		if lastPrinted != -1 && idx-lastPrinted > 1 {
			output = append(output, "--")
		}

		line := result.line
		if g.config.lineNumber {
			prefix := "-"
			if result.matched {
				prefix = ":"
			}
			line = fmt.Sprintf("%d%s%s", result.lineNum, prefix, line)
		}

		output = append(output, line)
		lastPrinted = idx
	}

	return output
}

func main() {
	after := flag.Int("A", 0, "Вывести N строк после каждой найденной строки")
	before := flag.Int("B", 0, "Вывести N строк до каждой найденной строки")
	context := flag.Int("C", 0, "Вывести N строк контекста вокруг найденной строки")
	count := flag.Bool("c", false, "Выводить только количество совпадающих строк")
	ignoreCase := flag.Bool("i", false, "Игнорировать регистр")
	invert := flag.Bool("v", false, "Инвертировать фильтр")
	fixed := flag.Bool("F", false, "Воспринимать шаблон как фиксированную строку")
	lineNumber := flag.Bool("n", false, "Выводить номер строки")

	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Использование: %s [ФЛАГИ] ШАБЛОН [ФАЙЛ]\n", os.Args[0])
		os.Exit(1)
	}

	pattern := args[0]
	filename := ""
	if len(args) > 1 {
		filename = args[1]
	}

	config := &Config{
		after:      *after,
		before:     *before,
		context:    *context,
		count:      *count,
		ignoreCase: *ignoreCase,
		invert:     *invert,
		fixed:      *fixed,
		lineNumber: *lineNumber,
		pattern:    pattern,
		filename:   filename,
	}

	grep, err := NewGrep(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	var reader io.Reader
	if filename == "" {
		reader = os.Stdin
	} else {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка открытия файла: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		reader = file
	}

	results, err := grep.Process(reader, filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка обработки: %v\n", err)
		os.Exit(1)
	}

	output := grep.FormatResults(results)
	for _, line := range output {
		fmt.Println(line)
	}
}
