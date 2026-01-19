package filter

import (
	"bufio"
	"fmt"
	"io"
	"regexp"

	"github.com/jdcommer/raus/config"
)

// Filter handles the log filtering logic
type Filter struct {
	config *config.Manager
}

// New creates a new Filter
func New(cfg *config.Manager) *Filter {
	return &Filter{config: cfg}
}

// Run reads from input, filters lines based on config, and writes to output
func (f *Filter) Run(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)

	// Increase buffer size to handle very long lines of log objects
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	// Regex to capture content inside square brackets: [ServiceName]
	serviceRegex := regexp.MustCompile(`\[([^\]]+)\]`)

	// Regex to detect start of a new NestJS log entry
	// Looking for [Nest] which is standard in NestJS logs
	newLogRegex := regexp.MustCompile(`\[Nest\]`)

	skipping := false

	// Regex to cleanup ANSI color codes for logic checks
	ansiRegex := regexp.MustCompile(`\x1b\[[0-9;]*m`)

	for scanner.Scan() {
		line := scanner.Text()

		// Create a clean version of the line for logic checks
		cleanLine := ansiRegex.ReplaceAllString(line, "")

		// Check if this line looks like the start of a new log entry
		isNewLog := newLogRegex.MatchString(cleanLine)

		if isNewLog {
			// It's a new log entry. We need to decide whether to skip it or not.
			// Reset skipping state initially for evaluation
			shouldSkip := false

			cfg := f.config.GetConfig()
			matches := serviceRegex.FindAllStringSubmatch(cleanLine, -1)

			for _, match := range matches {
				if len(match) > 1 {
					name := match[1]
					// Check against excludes
					for _, excluded := range cfg.Excludes {
						if name == excluded {
							shouldSkip = true
							break
						}
					}
				}
				if shouldSkip {
					break
				}
			}

			skipping = shouldSkip
		}

		// If we are not skipping, write the original line (preserving colors)
		if !skipping {
			_, err := fmt.Fprintln(output, line)
			if err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}
