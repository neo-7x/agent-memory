package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/neo-7x/agent-memory/internal/store"
)

const defaultDir = ".agent-memory"

func dataDir() string {
	if d := os.Getenv("AGENT_MEMORY_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, defaultDir)
}

func usage() {
	fmt.Fprintf(os.Stderr, `agent-memory — structured memory for AI agents

Usage:
  agent-memory add <key> <value> [--tags tag1,tag2]
  agent-memory get <key>
  agent-memory rm  <key>
  agent-memory list [--tag <tag>]
  agent-memory search <query>

Environment:
  AGENT_MEMORY_DIR   data directory (default: ~/.agent-memory)
`)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	s, err := store.New(dataDir())
	if err != nil {
		fatal("init store: %v", err)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "add":
		cmdAdd(s, args)
	case "get":
		cmdGet(s, args)
	case "rm", "delete":
		cmdRm(s, args)
	case "list", "ls":
		cmdList(s, args)
	case "search", "find":
		cmdSearch(s, args)
	default:
		usage()
	}
}

func cmdAdd(s *store.Store, args []string) {
	if len(args) < 2 {
		fatal("usage: agent-memory add <key> <value> [--tags tag1,tag2]")
	}
	key, value := args[0], args[1]
	var tags []string
	for i := 2; i < len(args); i++ {
		if args[i] == "--tags" && i+1 < len(args) {
			tags = strings.Split(args[i+1], ",")
			break
		}
	}
	s.Add(key, value, tags)
	if err := s.Save(); err != nil {
		fatal("save: %v", err)
	}
	fmt.Printf("✓ %s = %s\n", key, value)
}

func cmdGet(s *store.Store, args []string) {
	if len(args) < 1 {
		fatal("usage: agent-memory get <key>")
	}
	f, ok := s.Get(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "not found: %s\n", args[0])
		os.Exit(1)
	}
	fmt.Printf("%s = %s\n", f.Key, f.Value)
	if len(f.Tags) > 0 {
		fmt.Printf("tags: %s\n", strings.Join(f.Tags, ", "))
	}
	fmt.Printf("updated: %s\n", f.UpdatedAt.Format("2006-01-02 15:04:05"))
}

func cmdRm(s *store.Store, args []string) {
	if len(args) < 1 {
		fatal("usage: agent-memory rm <key>")
	}
	if !s.Delete(args[0]) {
		fmt.Fprintf(os.Stderr, "not found: %s\n", args[0])
		os.Exit(1)
	}
	if err := s.Save(); err != nil {
		fatal("save: %v", err)
	}
	fmt.Printf("✓ deleted %s\n", args[0])
}

func cmdList(s *store.Store, args []string) {
	var tag string
	for i := 0; i < len(args); i++ {
		if args[i] == "--tag" && i+1 < len(args) {
			tag = args[i+1]
			break
		}
	}
	facts := s.List(tag)
	if len(facts) == 0 {
		fmt.Println("(no facts)")
		return
	}
	for _, f := range facts {
		line := fmt.Sprintf("%s = %s", f.Key, f.Value)
		if len(f.Tags) > 0 {
			line += fmt.Sprintf("  [%s]", strings.Join(f.Tags, ", "))
		}
		fmt.Println(line)
	}
	fmt.Printf("\n%d fact(s)\n", len(facts))
}

func cmdSearch(s *store.Store, args []string) {
	if len(args) < 1 {
		fatal("usage: agent-memory search <query>")
	}
	query := strings.Join(args, " ")
	facts := s.Search(query)
	if len(facts) == 0 {
		fmt.Printf("no results for %q\n", query)
		return
	}
	for _, f := range facts {
		fmt.Printf("%s = %s\n", f.Key, f.Value)
	}
	fmt.Printf("\n%d result(s)\n", len(facts))
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
