// Package cli is logmind's 3 commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/thrillmade/logmind/v2/internal/version"
)

const (
	usage  = `logmind log "<what was decided>" -r "<why>"`
	docURL = "https://github.com/thrillmade/logmind/blob/main/docs/"
)

// help is what logmind --help prints. docs/design.md shows the same text.
const help = usage + ` [-a "<alternative>"]... [-i "<implication>"]...
  Write down why, in this branch's file.
logmind timeline [-n <count>] [--all]
  Print the reasons, newest first: 10 of them, or as many as you ask for.
logmind init
  Put the logmind block in AGENTS.md.
`

// The names 1.x had, which old hooks, merge drivers, and workflows still call.
var removed = strings.Fields("agents auto check-decisions check-links config context doctor file-structure " +
	"guard-commit headline install-hook rebase repomap search self-update show skill sync tree version warp")

// The flags each command takes. One ending in = takes a value. Those a command
// never reads are old ones, which are ignored.
var flags = map[string]string{
	"log":      "-r= -a= -i= -H= --headline= --stage= --no-commit --no-push --no-interactive",
	"timeline": "-n= --half= --all --full",
	"init": "--agents= --skill-install= --no-git --no-skill-install --no-interactive --refresh --all-agents " +
		"--github-actions --configure-github --install-hook --with-skdd --spec",
}

var short = map[string]string{"--help": "-h", "--reasoning": "-r", "--alternative": "-a", "--implication": "-i"}

type arguments struct {
	words []string
	flags map[string][]string
}

// Run runs one logmind command from dir and returns its exit code.
func Run(dir string, args []string, stdout, stderr io.Writer) int {
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--quiet" })
	if len(args) == 0 || len(args) == 1 && slices.Contains([]string{"help", "--help", "-h"}, args[0]) {
		fmt.Fprint(stdout, help)
		return 0
	}
	name, rest := args[0], args[1:]
	if name == "--version" && len(rest) == 0 {
		fmt.Fprintln(stdout, "logmind", version.Version)
		return 0
	}
	if slices.Contains(removed, name) {
		return gone(stderr, name)
	}
	if flags[name] == "" {
		return unknown(stderr, name)
	}
	a, bad := parse(rest, strings.Fields(flags[name]+" -h"))
	if flag, _, _ := strings.Cut(bad, "="); name == "timeline" && (flag == "--write" || flag == "--check") {
		return gone(stderr, "timeline "+flag)
	}
	if _, asked := a.flags["-h"]; asked && bad == "" {
		fmt.Fprint(stdout, help)
		return 0
	}
	if bad == "" && name != "log" && len(a.words) > 0 {
		bad = a.words[0]
	}
	switch {
	case bad != "":
		return unknown(stderr, bad)
	case name == "log":
		return runLog(dir, a, stdout, stderr)
	case name == "timeline":
		return runTimeline(dir, a, stdout, stderr)
	}
	return runInit(dir, stdout, stderr)
}

// parse splits args into words and flags. bad is the first flag it doesn't know.
func parse(args, known []string) (a arguments, bad string) {
	a.flags = map[string][]string{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			a.words = append(a.words, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			a.words = append(a.words, arg)
			continue
		}
		flag, value, attached := strings.Cut(arg, "=")
		if !strings.HasPrefix(arg, "--") && len(arg) > 2 { // -rwhy and -r=why
			flag, value, attached = arg[:2], strings.TrimPrefix(arg[2:], "="), true
		}
		if s, ok := short[flag]; ok {
			flag = s
		}
		if slices.Contains(known, flag+"=") {
			if !attached && i+1 < len(args) {
				i++
				value = args[i]
			}
		} else if !slices.Contains(known, flag) {
			return a, arg
		}
		a.flags[flag] = append(a.flags[flag], value)
	}
	return a, ""
}

func refuse(stderr io.Writer, why string) int {
	fmt.Fprintf(stderr, "logmind: %s Nothing was written.\n", why)
	return 1
}

func unknown(stderr io.Writer, word string) int {
	return refuse(stderr, fmt.Sprintf("%q isn't a word or flag logmind has. Run logmind --help.", word))
}

func noGit(stderr io.Writer, err error) int {
	return refuse(stderr, fmt.Sprintf("git can't tell which repository this is (%v).", err))
}

func gone(stderr io.Writer, name string) int {
	next := "To find what still calls it, run logmind init."
	if name == "show" || name == "search" || name == "context" {
		next = "To read the reasons, run logmind timeline."
	}
	fmt.Fprintf(stderr, "logmind: %s was removed in 2.0. Nothing was done, and nothing is blocked. %s\n", name, next)
	return 0
}

// inside follows the links on the way to root/name and returns the file they
// lead to, which may not exist yet. It fails if that is outside root.
func inside(root, name string) (string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path := root
	for _, part := range strings.Split(name, "/") {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode()&fs.ModeSymlink == 0 {
			continue
		}
		if err != nil {
			return "", err
		}
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return "", err
		}
		if path != root && !strings.HasPrefix(path, root+string(filepath.Separator)) {
			return "", fmt.Errorf("%s leads out of this repository", name)
		}
	}
	return path, nil
}
