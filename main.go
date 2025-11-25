package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ElectricSaw/olefs/olefs"
)

func main() {
	// Example usage of the olefs parser library
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <olefs_file_path>")
		return
	}

	filePath := os.Args[1]

	// Create a new parser
	parser, err := olefs.NewParser(filePath)
	if err != nil {
		log.Fatalf("Failed to create parser: %v", err)
	}
	defer parser.Close()

	// Parse the file
	file, err := parser.Parse()
	if err != nil {
		log.Fatalf("Failed to parse file: %v", err)
	}

	// Print parsed information
	fmt.Printf("Parsed olefs file: %s\n", filePath)
	fmt.Printf("Magic bytes: %v\n", file.Header.Magic)
	fmt.Printf("Version: %d\n", file.Header.Version)
	fmt.Printf("File size: %d\n", file.Header.FileSize)
	fmt.Printf("Entry count: %d\n", file.Header.EntryCount)
}
