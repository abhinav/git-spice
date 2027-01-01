package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.abhg.dev/gs/internal/cli"
)

//go:generate go test -run ^TestHelp$ -update

func TestHelp(t *testing.T) {
	oldName := cli.Name()
	cli.SetName("gs")
	defer cli.SetName(oldName)

	// Build Kong parser with the same configuration as main
	var cmd mainCmd
	parser, err := kong.New(&cmd,
		kong.Name("gs"),
		kong.Description("git-spice is a command line tool for stacking Git branches."),
		kong.Help(helpPrinter),
		kong.Exit(func(int) {}), // Don't actually exit in tests
		kong.Vars{
			"defaultPrompt": "true",
		},
	)
	require.NoError(t, err)

	type command struct {
		name string
		path []string
	}
	commands := []command{{name: "gs"}}

	// Visit each visible command group once, before its first leaf.
	seen := make(map[string]struct{})
	for _, node := range parser.Model.Leaves(true) {
		var path []string
		for n := node; n != nil && n.Type == kong.CommandNode; n = n.Parent {
			path = append([]string{n.Name}, path...)
		}

		for i := 1; i <= len(path); i++ {
			// Appending --help must not overwrite the next command in path.
			prefix := path[:i:i]
			name := strings.Join(prefix, " ")
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}

			commands = append(commands, command{name: name, path: prefix})
		}
	}

	for _, tc := range commands {
		t.Run(tc.name, func(t *testing.T) {
			// Generate help output by creating a parser with a buffer
			var helpBuf bytes.Buffer
			testParser, err := kong.New(&cmd,
				kong.Name("gs"),
				kong.Description("git-spice is a command line tool for stacking Git branches."),
				kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
				kong.Help(helpPrinter),
				kong.Exit(func(int) {}),
				kong.Writers(&helpBuf, &helpBuf),
				kong.Vars{
					"defaultPrompt": "true",
				},
			)
			require.NoError(t, err)

			_, _ = testParser.Parse(append(tc.path, "--help"))

			actual := helpBuf.String()

			// Determine golden file path
			filename := strings.ReplaceAll(tc.name, " ", "_") + ".txt"
			goldenPath := filepath.Join("testdata", "help", filename)

			if updateFlag() {
				// Update mode: write actual output to golden file
				err := os.MkdirAll(filepath.Dir(goldenPath), 0o755)
				require.NoError(t, err)
				err = os.WriteFile(goldenPath, []byte(actual), 0o644)
				require.NoError(t, err)
				t.Logf("Updated golden file: %s", goldenPath)
			} else {
				// Test mode: compare against golden file
				expected, err := os.ReadFile(goldenPath)
				require.NoError(t, err, "failed to read golden file: %s", goldenPath)
				assert.Equal(t, string(expected), actual)
			}
		})
	}
}
