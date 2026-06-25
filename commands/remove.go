package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func REMOVE(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("remove no recibe banderas sin valor")
	}

	route, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	route = strings.TrimSpace(route)

	if route == "" {
		return fmt.Errorf("-path no puede estar vacío")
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

	if err := filesystem.RemovePath(
		file,
		session.Mounted.Start,
		route,
		session.UID,
		session.GID,
		session.Username,
	); err != nil {
		return err
	}

	fmt.Println("Ruta eliminada correctamente")
	fmt.Println("Path:", route)

	return nil
}
