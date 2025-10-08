package main

import (
	"fmt"
	"time"

	"gocv.io/x/gocv"
)

func main() {
	webcam, err := gocv.OpenVideoCapture(0)
	if err != nil {
		fmt.Println("Error abriendo cámara:", err)
		return
	}
	defer webcam.Close()

	window := gocv.NewWindow("SmartSlide - Detección de cambio")
	defer window.Close()

	// Variables para imágenes
	frame := gocv.NewMat()
	prevFrame := gocv.NewMat()
	diff := gocv.NewMat()

	// Espera para estabilizar la cámara
	time.Sleep(2 * time.Second)

	for {
		if ok := webcam.Read(&frame); !ok {
			fmt.Println("No se pudo leer frame")
			break
		}
		if frame.Empty() {
			continue
		}

		// Convertir a escala de grises
		gray := gocv.NewMat()
		gocv.CvtColor(frame, &gray, gocv.ColorBGRToGray)

		// Calcular diferencia con el frame anterior
		if !prevFrame.Empty() {
			gocv.AbsDiff(gray, prevFrame, &diff)

			// Aplicar umbral para detectar diferencias
			gocv.Threshold(diff, &diff, 30, 255, gocv.ThresholdBinary)

			// Calcular porcentaje de cambio
			cambio := gocv.CountNonZero(diff)
			fmt.Println("Nivel de cambio:", cambio)

			if cambio > 50000 { // Ajusta este valor según pruebas
				filename := fmt.Sprintf("captures/captura_%d.jpg", time.Now().Unix())
				gocv.IMWrite(filename, frame)
				fmt.Println("Cambio detectado. Imagen guardada:", filename)
			}
		}

		// Mostrar resultado
		window.IMShow(frame)
		if window.WaitKey(10) == 27 { // tecla ESC para salir
			break
		}

		gray.CopyTo(&prevFrame)
	}
}
