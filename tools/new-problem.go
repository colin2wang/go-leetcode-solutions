package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Input problem number: ")
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("read input:", err)
		os.Exit(1)
	}
	var number int
	if _, err := fmt.Sscanf(strings.TrimSpace(line), "%d", &number); err != nil || number <= 0 {
		fmt.Println("invalid problem number:", strings.TrimSpace(line))
		os.Exit(1)
	}

	fmt.Print("Input problem name: ")
	line, err = reader.ReadString('\n')
	if err != nil {
		fmt.Println("read input:", err)
		os.Exit(1)
	}
	name := strings.TrimSpace(line)
	if name == "" {
		fmt.Println("empty problem name")
		os.Exit(1)
	}

	content, err := os.ReadFile("./tools/problem-template.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fileName := fmt.Sprintf("./problems/%04d-%s_test.go", number, name)
	if _, err := os.Stat(fileName); err == nil {
		fmt.Println("file already exists:", fileName)
		os.Exit(1)
	}
	if err := os.WriteFile(fileName, content, 0644); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("created", fileName)
}
