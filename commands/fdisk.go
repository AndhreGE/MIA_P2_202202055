package commands

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/structs"
	"proyecto1/utils"
)

const maxInt32FDISK = int64(1<<31 - 1)

type freeSpace struct {
	Start int64
	Size  int64
}

func FDISK(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"size":   true,
		"unit":   true,
		"path":   true,
		"type":   true,
		"fit":    true,
		"name":   true,
		"delete": true,
		"add":    true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("fdisk no recibe banderas sin valor")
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

	file, err := os.OpenFile(path, os.O_RDWR, 0666)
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

	_, hasDelete := cmd.Params["delete"]
	_, hasAdd := cmd.Params["add"]

	if hasDelete && hasAdd {
		return fmt.Errorf("no se puede usar -delete y -add en el mismo comando")
	}

	if hasDelete {
		deleteMode := strings.ToLower(strings.TrimSpace(cmd.Params["delete"]))

		if deleteMode != "fast" && deleteMode != "full" {
			return fmt.Errorf("-delete inválido: use fast o full")
		}

		if !confirmPartitionDelete(name) {
			fmt.Println("Eliminación cancelada")
			return nil
		}

		return deletePartition(file, &mbr, name, deleteMode)
	}

	if hasAdd {
		unit := strings.ToUpper(strings.TrimSpace(cmd.Params["unit"]))
		if unit == "" {
			unit = "K"
		}

		addBytes, err := parseSizeValueToBytes(cmd.Params["add"], unit, true)
		if err != nil {
			return fmt.Errorf("-add inválido: %w", err)
		}

		if addBytes == 0 {
			return fmt.Errorf("-add no puede ser cero")
		}

		return resizePartition(file, &mbr, name, addBytes)
	}

	sizeText, ok := cmd.Params["size"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -size para crear una partición")
	}

	unit := strings.ToUpper(strings.TrimSpace(cmd.Params["unit"]))
	if unit == "" {
		unit = "K"
	}

	sizeBytes, err := parseSizeValueToBytes(sizeText, unit, false)
	if err != nil {
		return err
	}

	partitionType := strings.ToUpper(strings.TrimSpace(cmd.Params["type"]))
	if partitionType == "" {
		partitionType = "P"
	}

	if partitionType != "P" && partitionType != "E" && partitionType != "L" {
		return fmt.Errorf("-type inválido: use P, E o L")
	}

	fitParam := strings.ToUpper(strings.TrimSpace(cmd.Params["fit"]))
	if fitParam == "" {
		fitParam = "WF"
	}

	var fitByte byte

	switch fitParam {
	case "BF":
		fitByte = 'B'

	case "FF":
		fitByte = 'F'

	case "WF":
		fitByte = 'W'

	default:
		return fmt.Errorf("-fit inválido: use BF, FF o WF")
	}

	if len(name) > 16 {
		return fmt.Errorf("-name no puede tener más de 16 caracteres")
	}

	exists, err := partitionNameExists(file, mbr, name)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("ya existe una partición con el nombre: %s", name)
	}

	switch partitionType {
	case "P", "E":
		return createPrimaryOrExtendedPartition(file, &mbr, name, byte(partitionType[0]), fitByte, sizeBytes)

	case "L":
		return createLogicalPartition(file, mbr, name, fitByte, sizeBytes)

	default:
		return fmt.Errorf("-type inválido")
	}
}

func parseSizeValueToBytes(value string, unit string, allowNegative bool) (int64, error) {
	value = strings.TrimSpace(value)

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("debe ser un número entero")
	}

	if !allowNegative && number <= 0 {
		return 0, fmt.Errorf("-size debe ser mayor que cero")
	}

	multiplier, err := fdiskUnitMultiplier(unit)
	if err != nil {
		return 0, err
	}

	result := number * multiplier

	if result > maxInt32FDISK || result < -maxInt32FDISK {
		return 0, fmt.Errorf("el tamaño excede el máximo soportado")
	}

	return result, nil
}

func fdiskUnitMultiplier(unit string) (int64, error) {
	unit = strings.ToUpper(strings.TrimSpace(unit))

	if unit == "" {
		unit = "K"
	}

	switch unit {
	case "B":
		return 1, nil

	case "K":
		return 1024, nil

	case "M":
		return 1024 * 1024, nil

	default:
		return 0, fmt.Errorf("-unit inválido: use B, K o M")
	}
}

func confirmPartitionDelete(name string) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("¿Está seguro que desea eliminar la partición '%s'? [s/n]: ", name)

	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.ToLower(strings.TrimSpace(response))

	return response == "s" || response == "si" || response == "sí" || response == "y" || response == "yes"
}

func createPrimaryOrExtendedPartition(file *os.File, mbr *structs.MBR, name string, partitionType byte, fit byte, sizeBytes int64) error {
	if sizeBytes <= 0 {
		return fmt.Errorf("el tamaño de la partición debe ser mayor que cero")
	}

	if sizeBytes > maxInt32FDISK {
		return fmt.Errorf("el tamaño de la partición excede el máximo soportado")
	}

	if partitionType == 'E' && hasExtendedPartition(*mbr) {
		return fmt.Errorf("ya existe una partición extendida en el disco")
	}

	index := firstEmptyPartitionIndex(*mbr)
	if index == -1 {
		return fmt.Errorf("ya existen 4 particiones primarias/extendidas")
	}

	freeSpaces := getFreeSpaces(*mbr)

	selectedSpace, ok := chooseSpace(freeSpaces, sizeBytes, mbr.DskFit)
	if !ok {
		return fmt.Errorf("no hay espacio suficiente para crear la partición")
	}

	partition := structs.NewEmptyPartition()
	partition.PartStatus = '0'
	partition.PartType = partitionType
	partition.PartFit = fit
	partition.PartStart = int32(selectedSpace.Start)
	partition.PartSize = int32(sizeBytes)
	partition.PartName = stringToFixed16(name)
	partition.PartCorrelative = nextPartitionCorrelative(*mbr)

	mbr.MbrPartitions[index] = partition

	if err := utils.WriteStruct(file, 0, mbr); err != nil {
		return fmt.Errorf("no se pudo actualizar el MBR: %w", err)
	}

	if partitionType == 'E' {
		ebr := structs.NewEmptyEBR()
		ebr.PartFit = fit
		ebr.PartStart = -1
		ebr.PartSize = 0
		ebr.PartNext = -1

		if err := utils.WriteStruct(file, int64(partition.PartStart), &ebr); err != nil {
			return fmt.Errorf("no se pudo escribir el EBR inicial: %w", err)
		}
	}

	fmt.Println("Partición creada correctamente")
	fmt.Println("Nombre:", name)
	fmt.Println("Tipo:", string(partitionType))
	fmt.Println("Fit:", string(fit))
	fmt.Println("Inicio:", partition.PartStart)
	fmt.Println("Tamaño:", partition.PartSize, "bytes")

	return nil
}

func createLogicalPartition(file *os.File, mbr structs.MBR, name string, fit byte, sizeBytes int64) error {
	if sizeBytes <= 0 {
		return fmt.Errorf("el tamaño de la partición lógica debe ser mayor que cero")
	}

	if sizeBytes > maxInt32FDISK {
		return fmt.Errorf("el tamaño de la partición lógica excede el máximo soportado")
	}

	extendedIndex := findExtendedPartitionIndex(mbr)
	if extendedIndex == -1 {
		return fmt.Errorf("no existe una partición extendida para crear particiones lógicas")
	}

	extended := mbr.MbrPartitions[extendedIndex]
	extendedStart := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)
	ebrSize := int64(utils.SizeOf(structs.EBR{}))

	currentEBRPosition := extendedStart

	var ebr structs.EBR

	if err := utils.ReadStruct(file, currentEBRPosition, &ebr); err != nil {
		return fmt.Errorf("no se pudo leer el EBR inicial: %w", err)
	}

	if isEmptyEBR(ebr) {
		dataStart := currentEBRPosition + ebrSize

		if dataStart+sizeBytes > extendedEnd {
			return fmt.Errorf("no hay espacio suficiente dentro de la partición extendida")
		}

		newEBR := structs.NewEmptyEBR()
		newEBR.PartMount = '0'
		newEBR.PartFit = fit
		newEBR.PartStart = int32(dataStart)
		newEBR.PartSize = int32(sizeBytes)
		newEBR.PartNext = -1
		newEBR.PartName = stringToFixed16(name)

		if err := utils.WriteStruct(file, currentEBRPosition, &newEBR); err != nil {
			return fmt.Errorf("no se pudo escribir la partición lógica: %w", err)
		}

		fmt.Println("Partición lógica creada correctamente")
		fmt.Println("Nombre:", name)
		fmt.Println("Inicio EBR:", currentEBRPosition)
		fmt.Println("Inicio datos:", newEBR.PartStart)
		fmt.Println("Tamaño:", newEBR.PartSize, "bytes")

		return nil
	}

	for {
		if strings.EqualFold(fixed16ToString(ebr.PartName), name) {
			return fmt.Errorf("ya existe una partición con el nombre: %s", name)
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentEBRPosition || nextPosition >= extendedEnd {
			return fmt.Errorf("cadena de EBR corrupta")
		}

		currentEBRPosition = nextPosition

		if err := utils.ReadStruct(file, currentEBRPosition, &ebr); err != nil {
			return fmt.Errorf("no se pudo leer el siguiente EBR: %w", err)
		}
	}

	newEBRPosition := int64(ebr.PartStart) + int64(ebr.PartSize)
	newDataStart := newEBRPosition + ebrSize

	if newDataStart+sizeBytes > extendedEnd {
		return fmt.Errorf("no hay espacio suficiente dentro de la partición extendida")
	}

	ebr.PartNext = int32(newEBRPosition)

	if err := utils.WriteStruct(file, currentEBRPosition, &ebr); err != nil {
		return fmt.Errorf("no se pudo actualizar el EBR anterior: %w", err)
	}

	newEBR := structs.NewEmptyEBR()
	newEBR.PartMount = '0'
	newEBR.PartFit = fit
	newEBR.PartStart = int32(newDataStart)
	newEBR.PartSize = int32(sizeBytes)
	newEBR.PartNext = -1
	newEBR.PartName = stringToFixed16(name)

	if err := utils.WriteStruct(file, newEBRPosition, &newEBR); err != nil {
		return fmt.Errorf("no se pudo escribir la nueva partición lógica: %w", err)
	}

	fmt.Println("Partición lógica creada correctamente")
	fmt.Println("Nombre:", name)
	fmt.Println("Inicio EBR:", newEBRPosition)
	fmt.Println("Inicio datos:", newEBR.PartStart)
	fmt.Println("Tamaño:", newEBR.PartSize, "bytes")

	return nil
}

func deletePartition(file *os.File, mbr *structs.MBR, name string, mode string) error {
	index, partition, found := findPartitionIndexInMBR(*mbr, name)

	if found {
		if mode == "full" {
			if err := zeroRange(file, int64(partition.PartStart), int64(partition.PartSize)); err != nil {
				return fmt.Errorf("no se pudo limpiar el espacio de la partición: %w", err)
			}
		}

		mbr.MbrPartitions[index] = structs.NewEmptyPartition()

		if err := utils.WriteStruct(file, 0, mbr); err != nil {
			return fmt.Errorf("no se pudo actualizar el MBR: %w", err)
		}

		fmt.Println("Partición eliminada correctamente")
		fmt.Println("Nombre:", name)
		fmt.Println("Modo:", mode)

		return nil
	}

	logicalDeleted, err := deleteLogicalPartition(file, *mbr, name, mode)
	if err != nil {
		return err
	}

	if logicalDeleted {
		fmt.Println("Partición lógica eliminada correctamente")
		fmt.Println("Nombre:", name)
		fmt.Println("Modo:", mode)
		return nil
	}

	return fmt.Errorf("no existe una partición con el nombre: %s", name)
}

func deleteLogicalPartition(file *os.File, mbr structs.MBR, name string, mode string) (bool, error) {
	extendedIndex := findExtendedPartitionIndex(mbr)
	if extendedIndex == -1 {
		return false, nil
	}

	extended := mbr.MbrPartitions[extendedIndex]
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)
	ebrSize := int64(utils.SizeOf(structs.EBR{}))

	currentPosition := int64(extended.PartStart)
	previousPosition := int64(-1)

	var previousEBR structs.EBR

	for {
		var currentEBR structs.EBR

		if err := utils.ReadStruct(file, currentPosition, &currentEBR); err != nil {
			return false, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBR(currentEBR) {
			return false, nil
		}

		if strings.EqualFold(fixed16ToString(currentEBR.PartName), name) {
			if mode == "full" {
				if err := zeroRange(file, int64(currentEBR.PartStart), int64(currentEBR.PartSize)); err != nil {
					return false, fmt.Errorf("no se pudo limpiar el espacio de la partición lógica: %w", err)
				}
			}

			if previousPosition == -1 {
				if currentEBR.PartNext == -1 {
					empty := structs.NewEmptyEBR()

					if err := utils.WriteStruct(file, currentPosition, &empty); err != nil {
						return false, fmt.Errorf("no se pudo limpiar el EBR inicial: %w", err)
					}
				} else {
					var nextEBR structs.EBR

					if err := utils.ReadStruct(file, int64(currentEBR.PartNext), &nextEBR); err != nil {
						return false, fmt.Errorf("no se pudo leer el siguiente EBR: %w", err)
					}

					oldNextPosition := int64(currentEBR.PartNext)

					if err := utils.WriteStruct(file, currentPosition, &nextEBR); err != nil {
						return false, fmt.Errorf("no se pudo reubicar el siguiente EBR: %w", err)
					}

					if mode == "full" {
						if err := zeroRange(file, oldNextPosition, ebrSize); err != nil {
							return false, fmt.Errorf("no se pudo limpiar el EBR anterior: %w", err)
						}
					}
				}
			} else {
				previousEBR.PartNext = currentEBR.PartNext

				if err := utils.WriteStruct(file, previousPosition, &previousEBR); err != nil {
					return false, fmt.Errorf("no se pudo actualizar el EBR anterior: %w", err)
				}

				empty := structs.NewEmptyEBR()

				if mode == "full" {
					if err := zeroRange(file, currentPosition, ebrSize); err != nil {
						return false, fmt.Errorf("no se pudo limpiar el EBR eliminado: %w", err)
					}
				} else {
					if err := utils.WriteStruct(file, currentPosition, &empty); err != nil {
						return false, fmt.Errorf("no se pudo marcar el EBR como eliminado: %w", err)
					}
				}
			}

			return true, nil
		}

		if currentEBR.PartNext == -1 {
			break
		}

		nextPosition := int64(currentEBR.PartNext)

		if nextPosition <= currentPosition || nextPosition >= extendedEnd {
			return false, fmt.Errorf("cadena de EBR corrupta")
		}

		previousPosition = currentPosition
		previousEBR = currentEBR
		currentPosition = nextPosition
	}

	return false, nil
}

func resizePartition(file *os.File, mbr *structs.MBR, name string, addBytes int64) error {
	index, partition, found := findPartitionIndexInMBR(*mbr, name)

	if found {
		return resizePrimaryOrExtendedPartition(file, mbr, index, partition, addBytes)
	}

	resized, err := resizeLogicalPartition(file, *mbr, name, addBytes)
	if err != nil {
		return err
	}

	if resized {
		return nil
	}

	return fmt.Errorf("no existe una partición con el nombre: %s", name)
}

func resizePrimaryOrExtendedPartition(file *os.File, mbr *structs.MBR, index int, partition structs.Partition, addBytes int64) error {
	oldSize := int64(partition.PartSize)
	newSize := oldSize + addBytes

	if newSize <= 0 {
		return fmt.Errorf("la partición no puede quedar con tamaño menor o igual a cero")
	}

	if newSize > maxInt32FDISK {
		return fmt.Errorf("el nuevo tamaño excede el máximo soportado")
	}

	if addBytes > 0 {
		available := freeSpaceAfterPartition(*mbr, index)

		if addBytes > available {
			return fmt.Errorf("no hay espacio libre suficiente después de la partición")
		}
	} else {
		if partition.PartType == 'E' {
			usedEnd, err := maxUsedEndInExtended(file, partition)
			if err != nil {
				return err
			}

			newEnd := int64(partition.PartStart) + newSize

			if usedEnd > newEnd {
				return fmt.Errorf("no se puede reducir la extendida porque contiene particiones lógicas en ese espacio")
			}
		}

		releasedStart := int64(partition.PartStart) + newSize
		releasedSize := oldSize - newSize

		if err := zeroRange(file, releasedStart, releasedSize); err != nil {
			return fmt.Errorf("no se pudo limpiar el espacio reducido: %w", err)
		}
	}

	mbr.MbrPartitions[index].PartSize = int32(newSize)

	if err := utils.WriteStruct(file, 0, mbr); err != nil {
		return fmt.Errorf("no se pudo actualizar el MBR: %w", err)
	}

	fmt.Println("Partición redimensionada correctamente")
	fmt.Println("Nombre:", fixed16ToString(partition.PartName))
	fmt.Println("Tamaño anterior:", oldSize, "bytes")
	fmt.Println("Tamaño nuevo:", newSize, "bytes")

	return nil
}

func resizeLogicalPartition(file *os.File, mbr structs.MBR, name string, addBytes int64) (bool, error) {
	extendedIndex := findExtendedPartitionIndex(mbr)
	if extendedIndex == -1 {
		return false, nil
	}

	extended := mbr.MbrPartitions[extendedIndex]
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	currentPosition := int64(extended.PartStart)

	for {
		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentPosition, &ebr); err != nil {
			return false, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBR(ebr) {
			return false, nil
		}

		if strings.EqualFold(fixed16ToString(ebr.PartName), name) {
			oldSize := int64(ebr.PartSize)
			newSize := oldSize + addBytes

			if newSize <= 0 {
				return false, fmt.Errorf("la partición lógica no puede quedar con tamaño menor o igual a cero")
			}

			if newSize > maxInt32FDISK {
				return false, fmt.Errorf("el nuevo tamaño excede el máximo soportado")
			}

			if addBytes > 0 {
				currentEnd := int64(ebr.PartStart) + oldSize
				limit := extendedEnd

				if ebr.PartNext != -1 {
					limit = int64(ebr.PartNext)
				}

				available := limit - currentEnd

				if addBytes > available {
					return false, fmt.Errorf("no hay espacio libre suficiente después de la partición lógica")
				}
			} else {
				releasedStart := int64(ebr.PartStart) + newSize
				releasedSize := oldSize - newSize

				if err := zeroRange(file, releasedStart, releasedSize); err != nil {
					return false, fmt.Errorf("no se pudo limpiar el espacio reducido: %w", err)
				}
			}

			ebr.PartSize = int32(newSize)

			if err := utils.WriteStruct(file, currentPosition, &ebr); err != nil {
				return false, fmt.Errorf("no se pudo actualizar el EBR: %w", err)
			}

			fmt.Println("Partición lógica redimensionada correctamente")
			fmt.Println("Nombre:", name)
			fmt.Println("Tamaño anterior:", oldSize, "bytes")
			fmt.Println("Tamaño nuevo:", newSize, "bytes")

			return true, nil
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentPosition || nextPosition >= extendedEnd {
			return false, fmt.Errorf("cadena de EBR corrupta")
		}

		currentPosition = nextPosition
	}

	return false, nil
}

func maxUsedEndInExtended(file *os.File, extended structs.Partition) (int64, error) {
	ebrSize := int64(utils.SizeOf(structs.EBR{}))
	extendedStart := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	maxEnd := extendedStart + ebrSize
	currentPosition := extendedStart

	for {
		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentPosition, &ebr); err != nil {
			return 0, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBR(ebr) {
			return maxEnd, nil
		}

		ebrEnd := currentPosition + ebrSize
		dataEnd := int64(ebr.PartStart) + int64(ebr.PartSize)

		if ebrEnd > maxEnd {
			maxEnd = ebrEnd
		}

		if dataEnd > maxEnd {
			maxEnd = dataEnd
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentPosition || nextPosition >= extendedEnd {
			return 0, fmt.Errorf("cadena de EBR corrupta")
		}

		currentPosition = nextPosition
	}

	return maxEnd, nil
}

func freeSpaceAfterPartition(mbr structs.MBR, index int) int64 {
	partition := mbr.MbrPartitions[index]

	currentEnd := int64(partition.PartStart) + int64(partition.PartSize)
	limit := int64(mbr.MbrTamano)

	for i, other := range mbr.MbrPartitions {
		if i == index || isEmptyPartition(other) {
			continue
		}

		otherStart := int64(other.PartStart)

		if otherStart >= currentEnd && otherStart < limit {
			limit = otherStart
		}
	}

	return limit - currentEnd
}

func partitionNameExists(file *os.File, mbr structs.MBR, name string) (bool, error) {
	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		if strings.EqualFold(fixed16ToString(partition.PartName), name) {
			return true, nil
		}
	}

	extendedIndex := findExtendedPartitionIndex(mbr)
	if extendedIndex == -1 {
		return false, nil
	}

	extended := mbr.MbrPartitions[extendedIndex]
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	currentPosition := int64(extended.PartStart)

	for {
		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentPosition, &ebr); err != nil {
			return false, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBR(ebr) {
			return false, nil
		}

		if strings.EqualFold(fixed16ToString(ebr.PartName), name) {
			return true, nil
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentPosition || nextPosition >= extendedEnd {
			return false, fmt.Errorf("cadena de EBR corrupta")
		}

		currentPosition = nextPosition
	}

	return false, nil
}

func findPartitionIndexInMBR(mbr structs.MBR, name string) (int, structs.Partition, bool) {
	for index, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		if strings.EqualFold(fixed16ToString(partition.PartName), name) {
			return index, partition, true
		}
	}

	return -1, structs.Partition{}, false
}

func getFreeSpaces(mbr structs.MBR) []freeSpace {
	type interval struct {
		Start int64
		End   int64
	}

	var occupied []interval

	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		start := int64(partition.PartStart)
		end := start + int64(partition.PartSize)

		occupied = append(occupied, interval{
			Start: start,
			End:   end,
		})
	}

	sort.Slice(occupied, func(i int, j int) bool {
		return occupied[i].Start < occupied[j].Start
	})

	var spaces []freeSpace

	current := int64(utils.SizeOf(structs.MBR{}))
	diskEnd := int64(mbr.MbrTamano)

	for _, used := range occupied {
		if used.Start > current {
			spaces = append(spaces, freeSpace{
				Start: current,
				Size:  used.Start - current,
			})
		}

		if used.End > current {
			current = used.End
		}
	}

	if current < diskEnd {
		spaces = append(spaces, freeSpace{
			Start: current,
			Size:  diskEnd - current,
		})
	}

	return spaces
}

func chooseSpace(spaces []freeSpace, requestedSize int64, fit byte) (freeSpace, bool) {
	var selected freeSpace
	found := false

	switch fit {
	case 'B':
		for _, space := range spaces {
			if space.Size >= requestedSize {
				if !found || space.Size < selected.Size {
					selected = space
					found = true
				}
			}
		}

	case 'W':
		for _, space := range spaces {
			if space.Size >= requestedSize {
				if !found || space.Size > selected.Size {
					selected = space
					found = true
				}
			}
		}

	default:
		for _, space := range spaces {
			if space.Size >= requestedSize {
				return space, true
			}
		}
	}

	return selected, found
}

func firstEmptyPartitionIndex(mbr structs.MBR) int {
	for index, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			return index
		}
	}

	return -1
}

func isEmptyPartition(partition structs.Partition) bool {
	return partition.PartStart == -1 || partition.PartSize <= 0
}

func hasExtendedPartition(mbr structs.MBR) bool {
	return findExtendedPartitionIndex(mbr) != -1
}

func findExtendedPartitionIndex(mbr structs.MBR) int {
	for index, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		if partition.PartType == 'E' {
			return index
		}
	}

	return -1
}

func nextPartitionCorrelative(mbr structs.MBR) int32 {
	maxCorrelative := int32(0)

	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		if partition.PartCorrelative > maxCorrelative {
			maxCorrelative = partition.PartCorrelative
		}
	}

	return maxCorrelative + 1
}

func isEmptyEBR(ebr structs.EBR) bool {
	return ebr.PartSize <= 0 || fixed16ToString(ebr.PartName) == ""
}

func stringToFixed16(text string) [16]byte {
	var result [16]byte
	copy(result[:], []byte(text))
	return result
}

func fixed16ToString(data [16]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func zeroRange(file *os.File, start int64, size int64) error {
	if size <= 0 {
		return nil
	}

	if _, err := file.Seek(start, 0); err != nil {
		return err
	}

	buffer := make([]byte, 1024)
	remaining := size

	for remaining > 0 {
		writeSize := int64(len(buffer))

		if remaining < writeSize {
			writeSize = remaining
		}

		if _, err := file.Write(buffer[:writeSize]); err != nil {
			return err
		}

		remaining -= writeSize
	}

	return nil
}
