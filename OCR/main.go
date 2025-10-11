package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os/exec"
)

func main() {
	image := "prueba.png"
	output := "salida"

	cmd := exec.Command("tesseract", image, output, "-l", "spa")
	err := cmd.Run()
	if err != nil {
		log.Fatalf("Error ejecutando Tesseract: %v", err)
	}

	data, err := ioutil.ReadFile(output + ".txt")
	if err != nil {
		log.Fatalf("Error leyendo archivo de salida: %v", err)
	}

	fmt.Println(string(data))
}
