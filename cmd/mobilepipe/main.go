// mobilepipe renders one mobile pipeline spec as a Jenkinsfile and a Bamboo YAML spec, and lints it.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/gerardrecinto/mobilepipe/internal/pipe"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, errw io.Writer) int {
	if len(args) == 3 && args[0] == "script" {
		return script(args[1], args[2], out, errw)
	}
	if len(args) != 2 {
		fmt.Fprintln(errw, "usage: mobilepipe jenkins|bamboo|lint|lint-json SPEC.yaml\n       mobilepipe script android|ios SPEC.yaml   (the shell steps, to run a stage by hand)\n\nlint exits 1 when there is an error finding.")
		return 2
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintln(errw, "mobilepipe:", err)
		return 2
	}
	s, err := pipe.Parse(data)
	if err != nil {
		fmt.Fprintln(errw, "mobilepipe:", err)
		return 2
	}
	switch args[0] {
	case "jenkins":
		fmt.Fprint(out, pipe.Jenkinsfile(s))
	case "bamboo":
		y, err := pipe.BambooSpec(s)
		if err != nil {
			fmt.Fprintln(errw, "mobilepipe:", err)
			return 2
		}
		fmt.Fprint(out, y)
	case "lint", "lint-json":
		fs := pipe.Lint(s)
		if args[0] == "lint-json" {
			if fs == nil {
				fs = []pipe.Finding{}
			}
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			_ = enc.Encode(fs)
		} else {
			for _, f := range fs {
				fmt.Fprintf(out, "%s %s: %s\n    fix: %s\n", f.Severity, f.Rule, f.Message, f.Fix)
			}
			fmt.Fprintf(out, "%d findings\n", len(fs))
		}
		for _, f := range fs {
			if f.Severity == pipe.Error {
				return 1
			}
		}
	default:
		fmt.Fprintf(errw, "mobilepipe: unknown command %q\n", args[0])
		return 2
	}
	return 0
}

func script(stage, path string, out, errw io.Writer) int {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(errw, "mobilepipe:", err)
		return 2
	}
	s, err := pipe.Parse(data)
	if err != nil {
		fmt.Fprintln(errw, "mobilepipe:", err)
		return 2
	}
	text, err := pipe.StageScript(s, stage)
	if err != nil {
		fmt.Fprintln(errw, "mobilepipe:", err)
		return 2
	}
	fmt.Fprint(out, text)
	return 0
}
