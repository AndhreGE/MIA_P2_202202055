package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func EDIT(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"path":      true,
		"contenido": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("edit no recibe banderas sin valor")
	}

	route, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	contentPath, ok := cmd.Params["contenido"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -contenido")
	}

	route = strings.TrimSpace(route)
	contentPath = strings.TrimSpace(contentPath)

	if route == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if contentPath == "" {
		return fmt.Errorf("-contenido no puede estar vacío")
	}

	if _, err := os.Stat(contentPath); err != nil {
		return fmt.Errorf("el archivo indicado en -contenido no existe o no se puede leer: %w", err)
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

	if err := filesystem.EditFileContent(
		file,
		session.Mounted.Start,
		route,
		contentPath,
		session.UID,
		session.GID,
		session.Username,
	); err != nil {
		return err
	}

	fmt.Println("Archivo editado correctamente")
	fmt.Println("Path:", route)
	fmt.Println("Contenido cargado desde:", contentPath)

	return nil
}
