package envfile

import (
	"strings"
	"testing"
)

func TestParseAssignments(t *testing.T) {
	input := `
# comment
APP_ENV=dev
export API_URL="https://example.test"
EMPTY=
SPACED='hello world'
`

	got, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	want := []Assignment{
		{Key: "APP_ENV", Value: "dev"},
		{Key: "API_URL", Value: "https://example.test"},
		{Key: "EMPTY", Value: ""},
		{Key: "SPACED", Value: "hello world"},
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("assignment %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "missing equals", in: "SECRET_VALUE", want: "expected KEY=value assignment"},
		{name: "invalid key", in: "1SECRET=sensitive-value", want: `invalid environment variable name "1SECRET"`},
		{name: "unquoted whitespace", in: "SECRET=do not leak", want: "unquoted value contains whitespace"},
		{name: "unterminated quote", in: `SECRET="do-not-leak`, want: "unterminated quoted value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tt.in))
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.want)
			}
			if strings.Contains(err.Error(), "sensitive-value") || strings.Contains(err.Error(), "do-not-leak") {
				t.Fatalf("error leaked secret value: %q", err.Error())
			}
		})
	}
}

func TestRenderPOSIX(t *testing.T) {
	got := RenderPOSIX([]Assignment{
		{Key: "APP_ENV", Value: "dev"},
		{Key: "MESSAGE", Value: "hello world"},
		{Key: "QUOTE", Value: "it's fine"},
	})

	want := "export APP_ENV='dev'\nexport MESSAGE='hello world'\nexport QUOTE='it'\\''s fine'\n"
	if got != want {
		t.Fatalf("RenderPOSIX() = %q, want %q", got, want)
	}
}
