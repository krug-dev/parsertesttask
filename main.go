package main

import (
	"fmt"
	"log"
	"os"

	"parser/internal/parser"
)

func main() {
	demoMode := false
	for _, arg := range os.Args {
		if arg == "-demo" {
			demoMode = true
		}
	}

	fmt.Println("=== ПАРСЕР ТОВАРОВ ===")
	fmt.Println()

	log.Println("Creating parser...")
	p := parser.NewLentaParser()

	if demoMode {
		log.Println("Running in DEMO mode...")
		p.LoadMockData()
	} else {
		log.Println("Starting parse...")
		p.ParseWithColly()
	}

	p.PrintProducts()

	err := p.SaveToJSON("output/products.json")
	if err != nil {
		log.Printf("Error saving: %v", err)
	} else {
		log.Println("Data saved to output/products.json")
	}

	if len(p.GetProducts()) == 0 {
		fmt.Println("\nДля демонстрации: parser.exe -demo")
	}

	fmt.Println("\nDone!")
}
