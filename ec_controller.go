package main

import (
	"os"
	"strings"
)

const (
	cpuTempPath     = "/sys/devices/platform/msi-ec/cpu/realtime_temperature"
	coolerBoostPath = "/sys/devices/platform/msi-ec/cooler_boost"
)

// GetCPUTemp lee la temperatura actual de la CPU desde sysfs.
func GetCPUTemp() (string, error) {
	data, err := os.ReadFile(cpuTempPath)
	if err != nil {
		return "", err
	}
	// El archivo incluye un salto de línea, lo eliminamos.
	return strings.TrimSpace(string(data)), nil
}

// GetCoolerBoostStatus lee el estado actual del Cooler Boost.
func GetCoolerBoostStatus() (bool, error) {
	data, err := os.ReadFile(coolerBoostPath)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(data)) == "on", nil
}

// SetCoolerBoost activa o desactiva el Cooler Boost.
// ¡Esta función necesita privilegios de root para funcionar!
func SetCoolerBoost(enable bool) error {
	var data []byte
	if enable {
		data = []byte("on\n")
	} else {
		data = []byte("off\n")
	}
	// 0644 son los permisos del archivo
	return os.WriteFile(coolerBoostPath, data, 0644)
}
