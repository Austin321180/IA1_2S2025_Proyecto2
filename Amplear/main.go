package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error leyendo input.txt:", err)
		return
	}

	result, err := ExpandText(context.Background(), string(content))
	if err != nil {
		fmt.Println("Error IA:", err)
		return
	}

	fmt.Println("\n===== TEXTO AMPLIADO =====\n")
	fmt.Println(result)

	os.WriteFile("output_ampliado.txt", []byte(result), 0644)
	fmt.Println("\nGuardado en: output_ampliado.txt")
}
