package main

import (
	"fmt"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding" // <-- ¡Importamos el paquete de data binding!
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("MSI Control Center (Go Edition)")

	// --- PASO 1: Crear las fuentes de datos ---
	cpuTempData := binding.NewString()
	cpuTempData.Set("CPU Temp: ...") // Valor inicial

	coolerBoostData := binding.NewString()
	coolerBoostData.Set("Cooler Boost: Unknown") // Valor inicial

	// --- PASO 2: Conectar los widgets a los datos ---
	// Usamos NewLabelWithData para que la etiqueta "escuche" los cambios.
	cpuTempLabel := widget.NewLabelWithData(cpuTempData)
	coolerBoostStatusLabel := widget.NewLabelWithData(coolerBoostData)

	coolerBoostButton := widget.NewButton("Toggle Cooler Boost", func() {
		currentState, err := GetCoolerBoostStatus()
		if err != nil {
			log.Println("Error getting Cooler Boost status:", err)
			return
		}

		err = SetCoolerBoost(!currentState)
		if err != nil {
			log.Println("ERROR: Could not set Cooler Boost. Try running with sudo/pkexec.", err)
		}
	})

	// --- Lógica de Actualización ---
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		for range ticker.C {
			// Leemos los datos en el hilo de fondo
			temp, tempErr := GetCPUTemp()
			status, statusErr := GetCoolerBoostStatus()

			// --- PASO 3: Actualizar los datos (¡Esto es seguro desde cualquier hilo!) ---
			if tempErr != nil {
				cpuTempData.Set("CPU Temp: Error")
			} else {
				cpuTempData.Set(fmt.Sprintf("CPU Temp: %s°C", temp))
			}

			if statusErr != nil {
				coolerBoostData.Set("Cooler Boost: Error")
			} else {
				if status {
					coolerBoostData.Set("Cooler Boost: ON")
				} else {
					coolerBoostData.Set("Cooler Boost: OFF")
				}
			}
		}
	}()

	// --- Componer la Ventana ---
	content := container.NewVBox(
		cpuTempLabel,
		coolerBoostStatusLabel,
		coolerBoostButton,
	)

	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(300, 150))
	myWindow.ShowAndRun()
}
