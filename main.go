package main

import (
	"fmt"
	"github.com/tekindet/mux/config"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: mux <command> [project]")
		fmt.Println("Commands: start, new, list, stop, edit")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "start":
		cfg, err := config.Load(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %s\n", err)
			os.Exit(1)
		}
		fmt.Printf("Loaded: %+v\n", cfg)

	case "new":
		fmt.Println("new:", os.Args[2:])
	case "list":
		fmt.Println("list")
	case "stop":
		fmt.Println("stop:", os.Args[2:])
	case "edit":
		fmt.Println("edit:", os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
