package disk

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"proyecto1/structs"
)

const CarnetLastTwo = "55"

type MountedPartition struct {
	ID         string
	Path       string
	Name       string
	DiskNumber int
	Letter     byte
	Start      int32
	Size       int32
	Type       byte
	Fit        byte
	Partition  structs.Partition
}

var mountedPartitions []MountedPartition
var diskNumbers = make(map[string]int)
var mutex sync.Mutex

func AddMountedPartition(path string, name string, partition structs.Partition) (MountedPartition, error) {
	mutex.Lock()
	defer mutex.Unlock()

	absolutePath, err := filepath.Abs(path)
	if err == nil {
		path = absolutePath
	}

	path = filepath.Clean(path)

	for _, mounted := range mountedPartitions {
		if mounted.Path == path && strings.EqualFold(mounted.Name, name) {
			return mounted, fmt.Errorf("la partición ya está montada con el id: %s", mounted.ID)
		}
	}

	diskNumber, exists := diskNumbers[path]
	if !exists {
		diskNumber = len(diskNumbers) + 1
		diskNumbers[path] = diskNumber
	}

	letter, err := nextAvailableLetterForDisk(path)
	if err != nil {
		return MountedPartition{}, err
	}

	id := fmt.Sprintf("%s%d%c", CarnetLastTwo, diskNumber, letter)

	partition.PartStatus = '1'
	partition.PartCorrelative = int32(diskNumber)
	copy(partition.PartID[:], []byte(id))

	mountedPartition := MountedPartition{
		ID:         id,
		Path:       path,
		Name:       name,
		DiskNumber: diskNumber,
		Letter:     letter,
		Start:      partition.PartStart,
		Size:       partition.PartSize,
		Type:       partition.PartType,
		Fit:        partition.PartFit,
		Partition:  partition,
	}

	mountedPartitions = append(mountedPartitions, mountedPartition)

	return mountedPartition, nil
}

func GetMountedPartitionByID(id string) (MountedPartition, bool) {
	mutex.Lock()
	defer mutex.Unlock()

	id = normalizeMountID(id)

	for _, mounted := range mountedPartitions {
		if strings.EqualFold(normalizeMountID(mounted.ID), id) {
			return mounted, true
		}
	}

	return MountedPartition{}, false
}

func RemoveMountedPartitionByID(id string) (MountedPartition, error) {
	mutex.Lock()
	defer mutex.Unlock()

	id = normalizeMountID(id)

	for index, mounted := range mountedPartitions {
		if strings.EqualFold(normalizeMountID(mounted.ID), id) {
			mountedPartitions = append(mountedPartitions[:index], mountedPartitions[index+1:]...)
			return mounted, nil
		}
	}

	return MountedPartition{}, fmt.Errorf("no existe una partición montada con el id: %s", id)
}

func GetMountedPartitions() []MountedPartition {
	mutex.Lock()
	defer mutex.Unlock()

	result := make([]MountedPartition, len(mountedPartitions))
	copy(result, mountedPartitions)

	return result
}

func PrintMountedPartitions() {
	partitions := GetMountedPartitions()

	if len(partitions) == 0 {
		fmt.Println("No hay particiones montadas")
		return
	}

	fmt.Println("Particiones montadas:")

	for _, mounted := range partitions {
		fmt.Println("--------------------------------")
		fmt.Println("ID:      ", mounted.ID)
		fmt.Println("Nombre:  ", mounted.Name)
		fmt.Println("Ruta:    ", mounted.Path)
		fmt.Println("Tipo:    ", string(mounted.Type))
		fmt.Println("Inicio:  ", mounted.Start)
		fmt.Println("Tamaño:  ", mounted.Size, "bytes")
	}
}

func nextAvailableLetterForDisk(path string) (byte, error) {
	used := make(map[byte]bool)

	for _, mounted := range mountedPartitions {
		if mounted.Path == path {
			used[mounted.Letter] = true
		}
	}

	for letter := byte('A'); letter <= byte('Z'); letter++ {
		if !used[letter] {
			return letter, nil
		}
	}

	return 0, fmt.Errorf("ya no hay letras disponibles para montar más particiones en este disco")
}

func normalizeMountID(id string) string {
	id = strings.TrimSpace(id)

	if len(id) >= 2 && strings.EqualFold(id[:2], "XX") {
		return CarnetLastTwo + id[2:]
	}

	return id
}
