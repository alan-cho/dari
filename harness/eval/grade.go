package eval

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	herrors "dari/harness/errors"
	"dari/harness/tools"
)

type Status string

const (
	Passed        Status = "passed"
	WrongAnswer   Status = "wrong_answer"
	NoAnswer      Status = "no_answer"
	NoCode        Status = "no_code"
	TestsFailed   Status = "tests_failed"
	RequestFailed Status = "request_failed"
	GradeFailed   Status = "grade_failed"
	WrongOrders   Status = "wrong_orders"
	NoOrders      Status = "no_orders"
)

const (
	testTimeout     = 60 * time.Second
	solutionPackage = "solution"
	solutionModule  = "module solution\n\ngo 1.21\n"
)

var (
	answerPattern    = regexp.MustCompile(`(?i)answer[*\s]*:[*\s]*([^\n]+)`)
	codeBlockPattern = regexp.MustCompile("(?s)```go[^\\n]*\\n(.*?)```")
	packagePattern   = regexp.MustCompile(`(?m)^package\s+\w+\s*$`)
	numberPattern    = regexp.MustCompile(`-?\d[\d,]*(\.\d+)?`)
)

func Grade(ctx context.Context, c Case, reply string, testdataDir string, orders []tools.OrderLogEntry) (Status, error) {
	switch {
	case c.Suite == Coding:
		return gradeCode(ctx, filepath.Join(testdataDir, c.ID+"_test.go"), reply)
	case c.Orders != nil:
		return gradeOrders(c.Orders, orders), nil
	case c.Tolerance != nil:
		return gradeNumber(c.Answer, *c.Tolerance, reply)
	default:
		return gradeAnswer(c.Answer, reply), nil
	}
}

func gradeNumber(expected string, tolerance float64, reply string) (Status, error) {
	want, err := strconv.ParseFloat(expected, 64)
	if err != nil {
		return GradeFailed, herrors.New(herrors.GradeSetup, err)
	}
	answer, ok := lastAnswer(reply)
	if !ok {
		return NoAnswer, nil
	}
	got, ok := parseNumber(answer)
	if !ok {
		return NoAnswer, nil
	}
	if math.Abs(got-want) > tolerance {
		return WrongAnswer, nil
	}
	return Passed, nil
}

func parseNumber(answer string) (float64, bool) {
	match := numberPattern.FindString(answer)
	if match == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.ReplaceAll(match, ",", ""), 64)
	return value, err == nil
}

func gradeAnswer(expected string, reply string) Status {
	answer, ok := lastAnswer(reply)
	if !ok {
		return NoAnswer
	}
	if normalize(answer) != normalize(expected) {
		return WrongAnswer
	}
	return Passed
}

func lastAnswer(reply string) (string, bool) {
	matches := answerPattern.FindAllStringSubmatch(reply, -1)
	if len(matches) == 0 {
		return "", false
	}
	return matches[len(matches)-1][1], true
}

func normalize(answer string) string {
	fields := strings.Fields(strings.ToLower(answer))
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimFunc(fields[0], func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func gradeCode(ctx context.Context, testPath string, reply string) (Status, error) {
	code, ok := extractCode(reply)
	if !ok {
		return NoCode, nil
	}
	dir, err := os.MkdirTemp("", "dari-eval-")
	if err != nil {
		return GradeFailed, herrors.New(herrors.GradeSetup, err)
	}
	defer os.RemoveAll(dir)
	if err := writeModule(dir, testPath, solutionSource(code)); err != nil {
		return GradeFailed, herrors.New(herrors.GradeSetup, err)
	}
	if err := runTests(ctx, dir); err != nil {
		return TestsFailed, err
	}
	return Passed, nil
}

func extractCode(reply string) (string, bool) {
	match := codeBlockPattern.FindStringSubmatch(reply)
	if match == nil {
		return "", false
	}
	return match[1], true
}

func solutionSource(code string) string {
	return "package " + solutionPackage + "\n\n" + packagePattern.ReplaceAllString(code, "")
}

func writeModule(dir string, testPath string, solution string) error {
	test, err := os.ReadFile(testPath)
	if err != nil {
		return err
	}
	files := map[string]string{
		"go.mod":                solutionModule,
		"solution.go":           solution,
		filepath.Base(testPath): string(test),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func runTests(ctx context.Context, dir string) error {
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=-mod=mod")
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, output)
	}
	return nil
}
