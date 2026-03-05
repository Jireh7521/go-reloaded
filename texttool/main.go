package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
	}

	text := string(data)

	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		fmt.Println(i, words[i])
	}

	fmt.Println("input file:", inputFile)
	fmt.Println("output file:", outputFile)

	fmt.Println("File content:")
	fmt.Println(text)

	fmt.Println(words)

}
