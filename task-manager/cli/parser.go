package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// args includes the executable path, just like os.Args.
func ParseCommand(args []string) (string, []string, error) {
	if len(args) < 2 {
		return "help", nil, nil
	}
	if args[1] == "-h" || args[1] == "--help" {
		return "help", args[2:], nil
	}
	return args[1], args[2:], nil
}

func ParseTaskID(value string) (int, error) {
	id, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid task ID %q: %w", value, err)
	}
	if id < 1 {
		return 0, errors.New("task ID must be a positive integer")
	}
	return id, nil
}

// Each command has a separate FlagSet. Suppress automatic diagnostics
// so the entry point can report each error once.
func newFlags(command string) *flag.FlagSet {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func (c *CLI) parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(c.out)
			fs.Usage()
			return flag.ErrHelp
		}
		return fmt.Errorf("%s: %w (use %s --help)", fs.Name(), err, fs.Name())
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("%s: unexpected arguments %q", fs.Name(), fs.Args())
	}
	return nil
}

func parseIDs(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	ids := make([]int, 0, len(parts))
	for _, part := range parts {
		id, err := ParseTaskID(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func normalizePriority(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

func checkPriority(value string) error {
	switch value {
	case "LOW", "MEDIUM", "HIGH":
		return nil
	default:
		return fmt.Errorf("invalid priority %q (use LOW, MEDIUM or HIGH)", value)
	}
}
