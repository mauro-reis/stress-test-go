package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"stress-test/internal/cli"
	"stress-test/internal/tester"
)

func main() {
	config, err := cli.ParseArgs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao processar argumentos: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Iniciando teste de carga...\n\n")
	fmt.Printf("URL: %s\n", config.URL)
	fmt.Printf("Concorrência: %d\n", config.Concurrency)
	fmt.Println(strings.Repeat("=", 50))

	loadTester := tester.New(config)

	if err := loadTester.Run(); err != nil {
		log.Fatalf("Erro durante execução do teste: %v", err)
	}
}
