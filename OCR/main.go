package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Word struct {
	Word       string `json:"word"`
	Left       int    `json:"left"`
	Top        int    `json:"top"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Confidence int    `json:"confidence"`
}

func main() {
	imagePath := "prueba.png"
	tsvPrefix := "salida_tmp"
	tsvFile := tsvPrefix + ".tsv"
	jsonFile := "salida.json"
	outputImage := "resaltado.png"

	// Ejecutar Tesseract
	cmd := exec.Command("tesseract", imagePath, tsvPrefix, "-l", "spa", "--psm", "3", "-c", "tessedit_create_tsv=1")
	if err := cmd.Run(); err != nil {
		log.Fatalf("Error ejecutando Tesseract: %v", err)
	}

	words := ParseTSV(tsvFile)
	SaveJSON(words, jsonFile)
	fmt.Println("JSON creado:", jsonFile, "con", len(words), "palabras")

	if err := HighlightRandomParagraph(jsonFile, imagePath, outputImage); err != nil {
		log.Fatalf("Error subrayando párrafo: %v", err)
	}
	fmt.Println("Imagen resaltada guardada como:", outputImage)
}

func ParseTSV(tsvFile string) []Word {
	data, err := os.ReadFile(tsvFile)
	if err != nil {
		log.Fatalf("Error leyendo TSV: %v", err)
	}

	lines := strings.Split(string(data), "\n")
	var words []Word
	for i, line := range lines {
		if i == 0 {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 12 {
			continue
		}
		text := strings.TrimSpace(fields[11])
		if text == "" {
			continue
		}
		left, _ := strconv.Atoi(fields[6])
		top, _ := strconv.Atoi(fields[7])
		width, _ := strconv.Atoi(fields[8])
		height, _ := strconv.Atoi(fields[9])
		conf, _ := strconv.Atoi(fields[10])

		if width == 0 {
			width = 10
		}
		if height == 0 {
			height = 12
		}

		words = append(words, Word{
			Word:       text,
			Left:       left,
			Top:        top,
			Width:      width,
			Height:     height,
			Confidence: conf,
		})
	}
	return words
}

func SaveJSON(words []Word, jsonFile string) {
	file, err := os.Create(jsonFile)
	if err != nil {
		log.Fatalf("Error creando JSON: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(words); err != nil {
		log.Fatalf("Error escribiendo JSON: %v", err)
	}
}

// HighlightRandomParagraph subraya un párrafo aleatorio completo
func HighlightRandomParagraph(jsonFile, inputImage, outputImage string) error {
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		return err
	}
	var words []Word
	if err := json.Unmarshal(data, &words); err != nil {
		return err
	}

	// Agrupar palabras por párrafos
	var paragraphs [][]Word
	var current []Word
	for _, w := range words {
		current = append(current, w)
		if strings.HasSuffix(w.Word, ".") || strings.HasSuffix(w.Word, "!") || strings.HasSuffix(w.Word, "?") {
			paragraphs = append(paragraphs, current)
			current = []Word{}
		}
	}
	// Si quedaron palabras sin punto final, también lo agregamos como párrafo
	if len(current) > 0 {
		paragraphs = append(paragraphs, current)
	}

	if len(paragraphs) == 0 {
		return fmt.Errorf("no se detectaron párrafos")
	}

	// Elegir un párrafo aleatorio
	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(paragraphs))
	selected := paragraphs[index]

	fmt.Printf("Se subrayará el párrafo #%d de %d\n", index+1, len(paragraphs))

	// Abrir imagen original
	file, err := os.Open(inputImage)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, img.Bounds(), img, image.Point{}, draw.Src)

	red := color.RGBA{255, 0, 0, 255}

	// Subrayar todas las palabras de ese párrafo
	for _, w := range selected {
		yline := w.Top + w.Height + 2
		for x := w.Left; x < w.Left+w.Width && x < rgba.Bounds().Max.X; x++ {
			for t := 0; t < 3 && yline+t < rgba.Bounds().Max.Y; t++ {
				rgba.Set(x, yline+t, red)
			}
		}
	}

	outFile, err := os.Create(outputImage)
	if err != nil {
		return err
	}
	defer outFile.Close()
	return png.Encode(outFile, rgba)
}
