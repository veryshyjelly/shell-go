package main

import (
	"regexp"
	"strings"
)

var tokenRe = regexp.MustCompile(
	`'([^']+)'|"((?:[^"\\]|\\(?:"|\\|\$|` + "`" + `|n))*)"|((?:[[:alnum:]]|[-_/:.~]|\\.)+)|(\s+)`,
)

func tokenize(input string) []string {
	matches := tokenRe.FindAllStringSubmatch(input, -1)

	var tokens []string
	var current strings.Builder

	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}

	for _, m := range matches {
		switch {
		case m[1] != "":
			// single quoted
			current.WriteString(m[1])

		case m[2] != "":
			// double quoted
			current.WriteString(unescapeDoubleQuotes(m[2]))

		case m[3] != "":
			// unquoted
			current.WriteString(unescapeUnquoted(m[3]))

		case m[4] != "":
			// whitespace
			flush()
		}
	}

	flush()
	return tokens
}

func unescapeDoubleQuotes(s string) string {
	replacer := strings.NewReplacer(
		`\"`, `"`,
		`\\`, `\`,
		`\$`, `$`,
		"\\"+"`", "`",
		`\n`, "\n",
	)

	return replacer.Replace(s)
}

func unescapeUnquoted(s string) string {
	re := regexp.MustCompile(`\\(.)`)
	return re.ReplaceAllString(s, `$1`)
}
