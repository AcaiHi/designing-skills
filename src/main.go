package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// version is injected at build time via -ldflags "-X main.version=v1.0.0".
var version = "dev"

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "skill-lint %s\n", version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	case "check":
		return runCheckCommand(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "skill-lint: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runCheckCommand(args []string, stdout, stderr io.Writer) int {
	opts := Options{
		Root:    ".",
		Version: version,
	}
	asJSON := false
	ghAnnotations := os.Getenv("GITHUB_ACTIONS") == "true"
	ghAnnotationsSet := false
	posCount := 0

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			printUsage(stdout)
			return 0
		case arg == "--strict":
			opts.Strict = true
		case strings.HasPrefix(arg, "--strict="):
			b, err := parseBoolFlag(arg)
			if err != nil {
				fmt.Fprintf(stderr, "skill-lint: %v\n", err)
				return 2
			}
			opts.Strict = b
		case arg == "--json":
			asJSON = true
		case strings.HasPrefix(arg, "--json="):
			b, err := parseBoolFlag(arg)
			if err != nil {
				fmt.Fprintf(stderr, "skill-lint: %v\n", err)
				return 2
			}
			asJSON = b
		case arg == "--git-log":
			opts.GitLog = true
			opts.GitLogSet = true
		case arg == "--no-git-log":
			opts.GitLog = false
			opts.GitLogSet = true
		case strings.HasPrefix(arg, "--git-log="):
			b, err := parseBoolFlag(arg)
			if err != nil {
				fmt.Fprintf(stderr, "skill-lint: %v\n", err)
				return 2
			}
			opts.GitLog = b
			opts.GitLogSet = true
		case arg == "--github-annotations":
			ghAnnotations = true
			ghAnnotationsSet = true
		case strings.HasPrefix(arg, "--github-annotations="):
			b, err := parseBoolFlag(arg)
			if err != nil {
				fmt.Fprintf(stderr, "skill-lint: %v\n", err)
				return 2
			}
			ghAnnotations = b
			ghAnnotationsSet = true
		case arg == "--profile":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "skill-lint: --profile requires a value (basic|oss-skill)")
				return 2
			}
			i++
			opts.Profile = args[i]
			opts.ProfileSet = true
		case strings.HasPrefix(arg, "--profile="):
			opts.Profile = strings.TrimPrefix(arg, "--profile=")
			opts.ProfileSet = true
		case arg == "--file":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "skill-lint: --file requires a file path")
				return 2
			}
			i++
			opts.File = args[i]
		case strings.HasPrefix(arg, "--file="):
			opts.File = strings.TrimPrefix(arg, "--file=")
		case arg == "--pii":
			opts.PII = true
		case strings.HasPrefix(arg, "--pii="):
			b, err := parseBoolFlag(arg)
			if err != nil {
				fmt.Fprintf(stderr, "skill-lint: %v\n", err)
				return 2
			}
			opts.PII = b
		case arg == "--config":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "skill-lint: --config requires a file path")
				return 2
			}
			i++
			opts.ConfigPath = args[i]
		case strings.HasPrefix(arg, "--config="):
			opts.ConfigPath = strings.TrimPrefix(arg, "--config=")
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(stderr, "skill-lint: unknown flag %q\n", arg)
			return 2
		default:
			if posCount > 0 {
				fmt.Fprintf(stderr, "skill-lint: unexpected positional argument %q\n", arg)
				return 2
			}
			opts.Root = arg
			posCount++
		}
	}

	if opts.File != "" && posCount > 0 {
		fmt.Fprintln(stderr, "skill-lint: cannot combine --file with positional directory argument")
		return 2
	}

	rep, err := Run(opts)
	if err != nil {
		fmt.Fprintf(stderr, "skill-lint: %v\n", err)
		return 2
	}

	if asJSON {
		if err := rep.writeJSON(stdout); err != nil {
			fmt.Fprintf(stderr, "skill-lint: encode json: %v\n", err)
			return 2
		}
	} else {
		emitAnnotations := ghAnnotations
		if !ghAnnotationsSet {
			emitAnnotations = os.Getenv("GITHUB_ACTIONS") == "true"
		}
		rep.writeText(stdout, emitAnnotations)
	}

	if !rep.Passed {
		return 1
	}
	return 0
}

func parseBoolFlag(arg string) (bool, error) {
	eq := strings.IndexByte(arg, '=')
	if eq < 0 {
		return false, fmt.Errorf("invalid boolean flag %q", arg)
	}
	val := strings.ToLower(strings.TrimSpace(arg[eq+1:]))
	switch val {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value %q in %q", val, arg)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `skill-lint - Portable hygiene and quality linter for Agent Skill repositories

Usage:
  skill-lint check [dir] [flags]
  skill-lint check --file <path> [--pii] [--config <path>] [--json] [--strict]
  skill-lint version | --version

Flags:
  --profile basic|oss-skill   Rule profile (default: basic, or profile in .skill-lint.yml)
  --file <path>               Single-file / draft check mode (validates one file without repo walk)
  --pii                       Enable strict PII checks (emails, phones, banned_terms)
  --strict                    Promote warnings to errors (exit 1 on any warning)
  --json                      Output findings as JSON
  --git-log[=true|false]      Check git commit log for Co-Authored-By / AI attribution (auto in git repos)
  --no-git-log                Disable git commit log scanning
  --github-annotations        Emit GitHub Actions ::error/::warning annotations (auto when GITHUB_ACTIONS=true)
  --config <path>             Path to .skill-lint.yml config file

Exit codes:
  0  No errors (warnings allowed unless --strict)
  1  One or more errors found
  2  Invalid arguments, config error, or runtime environment error`)
}
