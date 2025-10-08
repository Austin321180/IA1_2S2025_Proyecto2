package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"time"

	"gocv.io/x/gocv"
)

func main() {
	// Intentar abrir cámara
	webcam, err := gocv.OpenVideoCapture(0)
	if err != nil {
		fmt.Println("Error abriendo cámara:", err)
		return
	}
	defer webcam.Close()

	// Crear carpeta para guardar capturas
	os.MkdirAll("captures", 0755)

	window := gocv.NewWindow("SmartSlide - Detección de cambio")
	defer window.Close()

	frame := gocv.NewMat()
	prevFrame := gocv.NewMat()
	diff := gocv.NewMat()

	var contadorCambio int
	umbralCambio := 9000        // Sensibilidad al cambio
	framesSostenidos := 5       // Requiere 5 frames con cambio antes de guardar
	cooldown := 3 * time.Second // Esperar antes de aceptar un nuevo cambio
	ultimoGuardado := time.Now().Add(-cooldown)

	fmt.Println("Iniciando detección de diapositivas...")
	time.Sleep(2 * time.Second)

	for {
		if ok := webcam.Read(&frame); !ok {
			fmt.Println("No se pudo leer frame, reintentando...")
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if frame.Empty() {
			continue
		}

		// Convertir a escala de grises y suavizar
		gray := gocv.NewMat()
		gocv.CvtColor(frame, &gray, gocv.ColorBGRToGray)
		gocv.GaussianBlur(gray, &gray, image.Pt(5, 5), 0, 0, gocv.BorderDefault)

		if !prevFrame.Empty() {
			// Diferencia de frames
			gocv.AbsDiff(gray, prevFrame, &diff)
			gocv.Threshold(diff, &diff, 25, 255, gocv.ThresholdBinary)
			cambio := gocv.CountNonZero(diff)

			fmt.Printf("🔹 Nivel de cambio: %d\n", cambio)

			if cambio > umbralCambio {
				contadorCambio++
			} else {
				contadorCambio = 0
			}

			// Si hay cambio sostenido y ha pasado el cooldown
			if contadorCambio >= framesSostenidos && time.Since(ultimoGuardado) > cooldown {
				filename := fmt.Sprintf("captures/slide_%d.jpg", time.Now().Unix())
				gocv.IMWrite(filename, frame)

				// Dibujar rectángulo visual
				gocv.Rectangle(&frame, image.Rect(10, 10, 300, 60), color.RGBA{0, 255, 0, 0}, 3)
				gocv.PutText(&frame, "Cambio detectado!", image.Pt(20, 45), gocv.FontHersheyPlain, 2.0, color.RGBA{0, 255, 0, 0}, 2)
				fmt.Println("Cambio detectado. Diapositiva guardada:", filename)

				ultimoGuardado = time.Now()
				contadorCambio = 0
			}

		}

		window.IMShow(frame)
		key := window.WaitKey(10)
		if key == 27 {
			fmt.Println("Saliendo del programa...")
			break
		}

		gray.CopyTo(&prevFrame)
	}
}
