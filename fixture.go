package main

const (
	stdoutRecord byte = 6
	stderrRecord byte = 7
)

type dimensions struct {
	Cols int
	Rows int
}

type commandOptions struct {
	Command string
	Cwd     string
	TTY     bool
	Shell   bool
	dimensions
}

func first(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
