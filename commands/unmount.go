package commands

import (
	"fmt"
	"os"
	"strings"
	"time"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/structs"
	"proyecto1/utils"
)

func UNMOUNT(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"id": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("unmount no recibe banderas sin valor")
	}

	id, ok := cmd.Params["id"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -id")
	}

	id = strings.TrimSpace(id)

	if id == "" {
		return fmt.Errorf("-id no puede estar vacío")
	}

	mounted, ok := disk.GetMountedPartitionByID(id)
	if !ok {
		return fmt.Errorf("no existe una partición montada con el id: %s", id)
	}

	// Si hay una sesión activa sobre esta partición, se cierra automáticamente.
	// Esto evita que quede una sesión apuntando a una partición desmontada.
	if session, active := disk.GetCurrentSession(); active {
		if strings.EqualFold(session.ID, mounted.ID) {
			_, err := disk.EndSession()
			if err != nil {
				return fmt.Errorf("no se pudo cerrar la sesión activa antes de desmontar: %w", err)
			}

			fmt.Println("Sesión activa cerrada automáticamente")
		}
	}

	// Si la partición ya tiene EXT2, actualizamos la fecha de desmontaje del superbloque.
	// Si no tiene EXT2, simplemente se ignora esta actualización.
	if err := updateUnmountTimeIfFormatted(mounted); err != nil {
		return err
	}

	removed, err := disk.RemoveMountedPartitionByID(id)
	if err != nil {
		return err
	}

	fmt.Println("Partición desmontada correctamente")
	fmt.Println("ID:", removed.ID)
	fmt.Println("Nombre:", removed.Name)
	fmt.Println("Ruta:", removed.Path)

	return nil
}

func updateUnmountTimeIfFormatted(mounted disk.MountedPartition) error {
	file, err := os.OpenFile(mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco para actualizar el superbloque: %w", err)
	}
	defer file.Close()

	var sb structs.SuperBlock

	if err := utils.ReadStruct(file, int64(mounted.Start), &sb); err != nil {
		return nil
	}

	if sb.SMagic != 0xEF53 {
		return nil
	}

	sb.SUMTime = currentDateBytesUnmount()

	if err := utils.WriteStruct(file, int64(mounted.Start), &sb); err != nil {
		return fmt.Errorf("no se pudo actualizar la fecha de desmontaje en el superbloque: %w", err)
	}

	return nil
}

func currentDateBytesUnmount() [20]byte {
	var result [20]byte
	copy(result[:], time.Now().Format("2006-01-02 15:04:05"))
	return result
}
