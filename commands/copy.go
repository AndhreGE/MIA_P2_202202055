package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func COPY(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"path":    true,
		"destino": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("copy no recibe banderas sin valor")
	}

	sourceRoute, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	destinationRoute, ok := cmd.Params["destino"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -destino")
	}

	sourceRoute = strings.TrimSpace(sourceRoute)
	destinationRoute = strings.TrimSpace(destinationRoute)

	if sourceRoute == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if destinationRoute == "" {
		return fmt.Errorf("-destino no puede estar vacío")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	file, err := os.OpenFile(session.Mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco de la sesión: %w", err)
	}
	defer file.Close()

	if err := filesystem.CopyPath(
		file,
		session.Mounted.Start,
		sourceRoute,
		destinationRoute,
		session.UID,
		session.GID,
		session.Username,
	); err != nil {
		return err
	}

	fmt.Println("Ruta copiada correctamente")
	fmt.Println("Origen:", sourceRoute)
	fmt.Println("Destino:", destinationRoute)

	return nil
}
