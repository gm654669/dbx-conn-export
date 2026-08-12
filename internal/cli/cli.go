// Package cli implements the command-line interface: subcommand dispatch,
// flag parsing, auto-discovery, interactive fallback, and output/exit-code
// conventions (0 success, 1 runtime error, 2 usage error).
package cli

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"dbx-conn-export/internal/dbxstore"
	"dbx-conn-export/internal/discover"
	"dbx-conn-export/internal/export"
	"dbx-conn-export/internal/version"
)

const usageText = `dbx-conn-export - export dbx (dbxio.com) connection info to JSON

Usage:
  dbx-conn-export [flags] [list|export]
  dbx-conn-export list                 list connection names and types only
  dbx-conn-export export               export all connections as pretty JSON (default)

Flags:
  --out <file>          write JSON to file instead of stdout
  --plain               export plaintext secrets (default is masked)
  --dbx-dir <path>      explicit path to dbx.db or its data directory
  --no-process          skip detection via a running DBX.exe process
  --non-interactive     fail instead of prompting when dbx.db is not found
  --version             print version and exit
  --help                show this help

Exit codes:
  0 success   1 runtime error   2 usage error
`

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	go func() {
		<-sig
		os.Exit(130)
	}()

	var (
		out            string
		plain          bool
		dbxDir         string
		nonInteractive bool
		noProcess      bool
		showVersion    bool
		showHelp       bool
	)

	fs := flag.NewFlagSet("dbx-conn-export", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors reported by the caller
	fs.StringVar(&out, "out", "", "")
	fs.BoolVar(&plain, "plain", false, "")
	fs.StringVar(&dbxDir, "dbx-dir", "", "")
	fs.BoolVar(&nonInteractive, "non-interactive", false, "")
	fs.BoolVar(&noProcess, "no-process", false, "")
	fs.BoolVar(&showVersion, "version", false, "")
	fs.BoolVar(&showHelp, "help", false, "")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if showHelp {
		fmt.Fprint(stderr, usageText)
		return 0
	}
	if showVersion {
		fmt.Fprintf(stdout, "dbx-conn-export %s\n", version.Version)
		return 0
	}

	// Flags may also appear after the subcommand; re-parse the remainder.
	sub := fs.Arg(0)
	rest := fs.Args()
	if sub != "" && sub != "export" && sub != "list" {
		fmt.Fprintf(stderr, "error: unknown subcommand %q\n", sub)
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if sub == "export" || sub == "list" {
		rest = fs.Args()[1:]
	}
	if len(rest) > 0 {
		fs2 := flag.NewFlagSet("dbx-conn-export", flag.ContinueOnError)
		fs2.SetOutput(io.Discard)
		fs2.StringVar(&out, "out", out, "")
		fs2.BoolVar(&plain, "plain", plain, "")
		fs2.StringVar(&dbxDir, "dbx-dir", dbxDir, "")
		fs2.BoolVar(&nonInteractive, "non-interactive", nonInteractive, "")
		fs2.BoolVar(&noProcess, "no-process", noProcess, "")
		if err := fs2.Parse(rest); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			fmt.Fprint(stderr, usageText)
			return 2
		}
	}

	res, err := discover.Find(discover.Options{
		ExplicitPath: dbxDir,
		DataDirEnv:   os.Getenv("DBX_DATA_DIR"),
		NoProcess:    noProcess,
	})
	if err != nil {
		if nonInteractive {
			fmt.Fprintln(stderr, "error: cannot locate dbx.db:", err)
			return 1
		}
		path, ok := promptForPath(stdin, stdout, stderr)
		if !ok {
			fmt.Fprintln(stderr, "error: no dbx.db path provided")
			return 1
		}
		res = &discover.Result{Path: path, Method: "interactive"}
	}

	db, err := dbxstore.Open(res.Path)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	defer db.Close()

	conns, err := dbxstore.Load(db)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	if sub == "list" {
		for _, c := range conns {
			fmt.Fprintf(stdout, "%s\t%s\n", c.Name(), c.Type())
		}
		if len(conns) == 0 {
			fmt.Fprintln(stdout, "(no connections)")
		}
		return 0
	}

	if plain {
		fmt.Fprintln(stderr, "warning: exporting plaintext passwords. The output is sensitive; store it securely and do not share or upload it.")
	}
	doc := export.Build(conns, export.Options{Masked: !plain, DataFile: res.Path})
	data, err := doc.JSON()
	if err != nil {
		fmt.Fprintln(stderr, "error: render JSON:", err)
		return 1
	}
	data = append(data, '\n')

	if out != "" {
		if err := os.WriteFile(out, data, 0o600); err != nil {
			fmt.Fprintln(stderr, "error: write output file:", err)
			return 1
		}
		fmt.Fprintf(stderr, "exported %d connection(s) to %s (found via %s)\n", len(conns), out, res.Method)
	} else {
		if _, err := stdout.Write(data); err != nil {
			fmt.Fprintln(stderr, "error: write stdout:", err)
			return 1
		}
	}
	return 0
}

// promptForPath interactively asks the user for a dbx.db path or data
// directory until a valid one is provided. Returns ok=false on EOF/abort.
func promptForPath(stdin io.Reader, stdout, stderr io.Writer) (string, bool) {
	r := bufio.NewReader(stdin)
	for {
		fmt.Fprint(stderr, "dbx data file not found. Enter the full path to dbx.db or its data directory (Ctrl+C to quit): ")
		line, err := r.ReadString('\n')
		if err != nil {
			return "", false
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p, err := discover.ResolveDBFile(line)
		if err != nil {
			fmt.Fprintln(stderr, "invalid path:", err)
			continue
		}
		return p, true
	}
}
