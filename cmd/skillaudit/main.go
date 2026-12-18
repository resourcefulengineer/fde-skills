// skillaudit reads the curated skill list and writes the data the site shows.
//
//	skillaudit meta     data/github.json    stars, licence, last push per repo
//	skillaudit files    data/skillmd.json   each skill's SKILL.md: description, headings, files
//	skillaudit read     data/audits.json    layer 1: skills.sh audits, version check, what the text asks for
//	skillaudit refresh  all three, in order
//
// Test runs (data/runs/) are written by a separate private tool that adds its own
// commands through extra.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	if c, ok := extra[os.Args[1]]; ok {
		var e *env
		if c.needsEnv {
			var err error
			if e, err = newEnv(); err != nil {
				fail(err)
			}
		}
		if err := c.run(e, os.Args[2:]); err != nil {
			fail(err)
		}
		return
	}
	steps := map[string]func(*env) error{"meta": meta, "files": files, "read": read}
	e, err := newEnv()
	if err != nil {
		fail(err)
	}
	switch cmd := os.Args[1]; cmd {
	case "refresh":
		for _, name := range []string{"meta", "files", "read"} {
			if err := steps[name](e); err != nil {
				fail(fmt.Errorf("%s: %w", name, err))
			}
		}
		if err := attention(e); err != nil {
			fail(err)
		}
	default:
		f, ok := steps[cmd]
		if !ok {
			usage()
		}
		if err := f(e); err != nil {
			fail(err)
		}
	}
}

// enough refuses to write a data file when far fewer results came back than expected.
// A change in skills.sh's page layout or a GitHub outage would otherwise wipe the site's
// data in one commit. The run fails instead, and GitHub emails the repo owner.
func enough(step string, got, want int) error {
	if want > 0 && got*10 < want*8 {
		return fmt.Errorf("%s: only %d of %d came back (under 80%%); not writing, the source may have changed", step, got, want)
	}
	return nil
}

// command is a subcommand registered from another file in this package.
type command struct {
	needsEnv bool
	run      func(e *env, args []string) error
}

var extra = map[string]command{}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: skillaudit meta|files|read|refresh   (run from the repo root)")
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "skillaudit:", err)
	os.Exit(1)
}
