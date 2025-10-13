package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Estructura de cada palabra con coordenadas y confianza
type Word struct {
	Word       string `json:"word"`
	Left       int    `json:"left"`
	Top        int    `json:"top"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Confidence int    `json:"confidence"`
}

func main() {
	image := "prueba.png"
	tsvPrefix := "salida_tmp"
	tsvFile := tsvPrefix + ".tsv"
	jsonFile := "salida.json"

	// 1️⃣ Ejecutar Tesseract para generar TSV
	// El último argumento ahora es el archivo de configuración.
	cmd := exec.Command("tesseract", image, tsvPrefix, "-l", "spa", "--psm", "3", "config_tsv.txt")

	err := cmd.Run()
	if err != nil {
		log.Fatalf("Error ejecutando Tesseract: %v", err)
	}
	// 2️⃣ Verificar que el TSV se generó
	if _, err := os.Stat(tsvFile); os.IsNotExist(err) {
		log.Fatalf("No se encontró el archivo TSV generado: %v", tsvFile)
	}

	// 3️⃣ Leer el TSV
	data, err := os.ReadFile(tsvFile)
	if err != nil {
		log.Fatalf("Error leyendo TSV: %v", err)
	}

	reader := csv.NewReader(strings.NewReader(string(data)))
	reader.Comma = '\t'
	lines, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Error parseando TSV: %v", err)
	}

	var words []Word

	// 4️⃣ Procesar cada línea del TSV
	for i, line := range lines {
		if i == 0 {
			continue // saltar encabezado
		}

		if len(line) < 12 {
			continue
		}

		text := strings.TrimSpace(line[11])
		if text == "" {
			continue
		}

		left, _ := strconv.Atoi(line[6])
		top, _ := strconv.Atoi(line[7])
		width, _ := strconv.Atoi(line[8])
		height, _ := strconv.Atoi(line[9])
		conf, _ := strconv.Atoi(line[10])

		w := Word{
			Word:       text,
			Left:       left,
			Top:        top,
			Width:      width,
			Height:     height,
			Confidence: conf,
		}

		words = append(words, w)
	}

	// 5️⃣ Guardar todas las palabras en JSON
	file, err := os.Create(jsonFile)
	if err != nil {
		log.Fatalf("Error creando JSON: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(words)
	if err != nil {
		log.Fatalf("Error escribiendo JSON: %v", err)
	}

	fmt.Println("JSON creado correctamente:", jsonFile, "con", len(words), "palabras")
}
