package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func RENAME(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("rename no recibe banderas sin valor")
	}

	route, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	newName, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	route = strings.TrimSpace(route)
	newName = strings.TrimSpace(newName)

	if route == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if newName == "" {
		return fmt.Errorf("-name no puede estar vacío")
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

	if err := filesystem.RenamePath(
		file,
		session.Mounted.Start,
		route,
		newName,
		session.UID,
		session.GID,
		session.Username,
	); err != nil {
		return err
	}

	fmt.Println("Ruta renombrada correctamente")
	fmt.Println("Path anterior:", route)
	fmt.Println("Nuevo nombre:", newName)

	return nil
}
