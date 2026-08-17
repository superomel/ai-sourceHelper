package envfile

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode"
)

type Assignment struct {
	Key   string
	Value string
}

func Parse(reader io.Reader) ([]Assignment, error) {
	scanner := bufio.NewScanner(reader)
	assignments := []Assignment{}
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}

		assignment, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		assignments = append(assignments, assignment)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

func RenderPOSIX(assignments []Assignment) string {
	var builder strings.Builder
	for _, assignment := range assignments {
		builder.WriteString("export ")
		builder.WriteString(assignment.Key)
		builder.WriteByte('=')
		builder.WriteString(quotePOSIX(assignment.Value))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func parseLine(line string) (Assignment, error) {
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return Assignment{}, fmt.Errorf("expected KEY=value assignment")
	}

	key = strings.TrimSpace(key)
	if !validKey(key) {
		return Assignment{}, fmt.Errorf("invalid environment variable name %q", key)
	}

	value = strings.TrimSpace(value)
	parsedValue, err := parseValue(value)
	if err != nil {
		return Assignment{}, err
	}

	return Assignment{Key: key, Value: parsedValue}, nil
}

func validKey(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func parseValue(value string) (string, error) {
	if value == "" {
		return "", nil
	}

	if strings.HasPrefix(value, "'") || strings.HasPrefix(value, "\"") {
		quote := value[0]
		if len(value) < 2 || value[len(value)-1] != quote {
			return "", fmt.Errorf("unterminated quoted value")
		}
		value = value[1 : len(value)-1]
		if quote == '"' {
			value = strings.ReplaceAll(value, `\"`, `"`)
			value = strings.ReplaceAll(value, `\\`, `\`)
		}
		return value, nil
	}

	if strings.ContainsAny(value, " \t") {
		return "", fmt.Errorf("unquoted value contains whitespace")
	}
	return value, nil
}

func quotePOSIX(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
