package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/structs"
	"proyecto1/utils"
)

func MOUNT(cmd analyzer.Command) error {
	if len(cmd.Params) == 0 && len(cmd.Flags) == 0 {
		disk.PrintMountedPartitions()
		return nil
	}

	if err := validateParams(cmd, map[string]bool{
		"path": true,
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mount no recibe banderas sin valor")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)

	if path == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if name == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("no se pudo obtener la ruta absoluta del disco: %w", err)
	}

	file, err := os.OpenFile(absolutePath, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var mbr structs.MBR

	if err := utils.ReadStruct(file, 0, &mbr); err != nil {
		return fmt.Errorf("no se pudo leer el MBR: %w", err)
	}

	if mbr.MbrTamano <= 0 {
		return fmt.Errorf("el archivo no parece tener un MBR válido")
	}

	partition, found := findPrimaryOrExtendedPartitionByNameMount(mbr, name)

	if !found {
		logicalPartition, logicalFound, err := findLogicalPartitionByNameMount(file, mbr, name)
		if err != nil {
			return err
		}

		if !logicalFound {
			return fmt.Errorf("no existe una partición con el nombre: %s", name)
		}

		partition = logicalPartition
	}

	mounted, err := disk.AddMountedPartition(absolutePath, fixed16ToStringMount(partition.PartName), partition)
	if err != nil {
		return err
	}

	fmt.Println("Partición montada correctamente")
	fmt.Println("ID:", mounted.ID)
	fmt.Println("Nombre:", mounted.Name)
	fmt.Println("Tipo:", string(mounted.Type))
	fmt.Println("Ruta:", mounted.Path)
	fmt.Println("Inicio:", mounted.Start)
	fmt.Println("Tamaño:", mounted.Size, "bytes")

	return nil
}

func findPrimaryOrExtendedPartitionByNameMount(mbr structs.MBR, name string) (structs.Partition, bool) {
	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartitionMount(partition) {
			continue
		}

		partitionName := fixed16ToStringMount(partition.PartName)

		if strings.EqualFold(partitionName, name) {
			return partition, true
		}
	}

	return structs.Partition{}, false
}

func findLogicalPartitionByNameMount(file *os.File, mbr structs.MBR, name string) (structs.Partition, bool, error) {
	extended, exists := findExtendedPartitionMount(mbr)
	if !exists {
		return structs.Partition{}, false, nil
	}

	currentEBRPosition := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	for {
		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentEBRPosition, &ebr); err != nil {
			return structs.Partition{}, false, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBRMount(ebr) {
			return structs.Partition{}, false, nil
		}

		ebrName := fixed16ToStringMount(ebr.PartName)

		if strings.EqualFold(ebrName, name) {
			partition := structs.Partition{
				PartStatus:      '0',
				PartType:        'L',
				PartFit:         ebr.PartFit,
				PartStart:       ebr.PartStart,
				PartSize:        ebr.PartSize,
				PartName:        ebr.PartName,
				PartCorrelative: 0,
				PartID:          [4]byte{},
			}

			return partition, true, nil
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentEBRPosition || nextPosition >= extendedEnd {
			return structs.Partition{}, false, fmt.Errorf("cadena de EBR corrupta")
		}

		currentEBRPosition = nextPosition
	}

	return structs.Partition{}, false, nil
}

func findExtendedPartitionMount(mbr structs.MBR) (structs.Partition, bool) {
	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartitionMount(partition) {
			continue
		}

		if partition.PartType == 'E' {
			return partition, true
		}
	}

	return structs.Partition{}, false
}

func fixed16ToStringMount(data [16]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func isEmptyPartitionMount(partition structs.Partition) bool {
	return partition.PartStart == -1 || partition.PartSize <= 0
}

func isEmptyEBRMount(ebr structs.EBR) bool {
	return ebr.PartSize <= 0 || fixed16ToStringMount(ebr.PartName) == ""
}
