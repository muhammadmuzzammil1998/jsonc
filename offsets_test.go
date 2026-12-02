package jsonc

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestMaskComments(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"line endings", " //xy\r\n\t#\té\n", "     \r\n\t \t  \n"},
		{"block with whitespace", "1/*a\n\t\r\nb*/2", "1   \n\t\r\n   2"},
		{"comment ending at EOF", "1 // x", "1     "},
		{"carriage return", "#a\rtrue", "  \rtrue"},
		{"unterminated block", "/*ok*/ 1 /* unterminated", "       1 /* unterminated"},
		{"plain slash", "/x", "/x"},
		{"hash following a string", `"a\\"#tag`, `"a\\"    `},
		{"markers in a string", `"https://x/\"/*#*/"`, `"https://x/\"/*#*/"`},
		{"markers inside a comment", "/*\" // #*/true", "          true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := []byte(tc.input)
			if got := string(MaskComments(src)); got != tc.want {
				t.Errorf("MaskComments(%q) = %q, want %q", tc.input, got, tc.want)
			}
			if string(src) != tc.input {
				t.Errorf("source changed to %q", src)
			}
		})
	}
}

func TestMaskCommentsUnmarshal(t *testing.T) {
	src := []byte("{\r\n# settings\r\n\"url\": /* 注释 */ \"https://example.com/#home\" // end\r\n}")
	var value struct{ URL string }
	if err := json.Unmarshal(MaskComments(src), &value); err != nil {
		t.Fatal(err)
	}
	if value.URL != "https://example.com/#home" {
		t.Errorf("decoded URL = %q", value.URL)
	}
}

func TestMaskCommentsSyntaxErrorOffset(t *testing.T) {
	src := []byte("{\r\n  // description: é\r\n  \"field\": \"value\",\r\n}\r\n")
	var value interface{}
	err := json.Unmarshal(MaskComments(src), &value)
	syntaxErr, ok := err.(*json.SyntaxError)
	if !ok {
		t.Fatalf("expected a syntax error for the trailing comma, got %v", err)
	}
	if want := int64(bytes.IndexByte(src, '}') + 1); syntaxErr.Offset != want {
		t.Errorf("syntax error at byte %d, want %d in the input", syntaxErr.Offset, want)
	}
}
