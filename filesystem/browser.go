package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"

	"proyecto1/structs"
	"proyecto1/utils"
)

type FileSystemEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	InodeIndex  int32  `json:"inodeIndex"`
	Size        int32  `json:"size"`
	Permissions string `json:"permissions"`
	UID         int32  `json:"uid"`
	GID         int32  `json:"gid"`
}

type DirectoryListing struct {
	Path      string            `json:"path"`
	Inode     int32             `json:"inode"`
	Type      string            `json:"type"`
	Entries   []FileSystemEntry `json:"entries"`
	Total     int               `json:"total"`
	Partition int32             `json:"partitionStart"`
}

type FileContentResult struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Inode       int32  `json:"inode"`
	Type        string `json:"type"`
	Size        int32  `json:"size"`
	Permissions string `json:"permissions"`
	UID         int32  `json:"uid"`
	GID         int32  `json:"gid"`
	Content     string `json:"content"`
}

func ListDirectory(file *os.File, partitionStart int32, route string) (DirectoryListing, error) {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return DirectoryListing{}, err
	}

	route = cleanFSPathP2(route)

	inodeIndex, err := findInodeIndexByPathP2(file, sb, route)
	if err != nil {
		return DirectoryListing{}, err
	}

	inode, err := readInodeP2(file, sb, inodeIndex)
	if err != nil {
		return DirectoryListing{}, err
	}

	if inode.IType != '0' {
		return DirectoryListing{}, fmt.Errorf("la ruta no es una carpeta: %s", route)
	}

	folderEntries, err := listFolderEntriesP2(file, sb, inode)
	if err != nil {
		return DirectoryListing{}, err
	}

	result := DirectoryListing{
		Path:      route,
		Inode:     inodeIndex,
		Type:      "folder",
		Entries:   []FileSystemEntry{},
		Partition: partitionStart,
	}

	for _, entry := range folderEntries {
		if entry.Name == "." || entry.Name == ".." {
			continue
		}

		childInode, err := readInodeP2(file, sb, entry.InodeIndex)
		if err != nil {
			return DirectoryListing{}, err
		}

		entryType := inodeTypeTextBrowser(childInode.IType)
		childPath := buildChildPathBrowser(route, entry.Name)

		result.Entries = append(result.Entries, FileSystemEntry{
			Name:        entry.Name,
			Path:        childPath,
			Type:        entryType,
			InodeIndex:  entry.InodeIndex,
			Size:        childInode.ISize,
			Permissions: permissionsTextBrowser(childInode.IPerm),
			UID:         childInode.IUid,
			GID:         childInode.IGid,
		})
	}

	result.Total = len(result.Entries)

	return result, nil
}

func ReadFileForBrowser(file *os.File, partitionStart int32, route string) (FileContentResult, error) {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return FileContentResult{}, err
	}

	route = cleanFSPathP2(route)

	inodeIndex, err := findInodeIndexByPathP2(file, sb, route)
	if err != nil {
		return FileContentResult{}, err
	}

	inode, err := readInodeP2(file, sb, inodeIndex)
	if err != nil {
		return FileContentResult{}, err
	}

	if inode.IType != '1' {
		return FileContentResult{}, fmt.Errorf("la ruta no es un archivo: %s", route)
	}

	content, err := readFileContentBrowser(file, sb, inode)
	if err != nil {
		return FileContentResult{}, err
	}

	return FileContentResult{
		Path:        route,
		Name:        pathpkg.Base(route),
		Inode:       inodeIndex,
		Type:        "file",
		Size:        inode.ISize,
		Permissions: permissionsTextBrowser(inode.IPerm),
		UID:         inode.IUid,
		GID:         inode.IGid,
		Content:     string(content),
	}, nil
}

func readFileContentBrowser(file *os.File, sb structs.SuperBlock, inode structs.Inode) ([]byte, error) {
	if inode.IType != '1' {
		return nil, fmt.Errorf("el inodo no corresponde a un archivo")
	}

	blockSize := int(sb.SBlockSize)
	if blockSize <= 0 {
		blockSize = 64
	}

	remaining := int(inode.ISize)

	if remaining < 0 {
		return nil, fmt.Errorf("tamaño de archivo inválido")
	}

	result := make([]byte, 0, remaining)

	for i := 0; i < 12 && remaining > 0; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		var fileBlock structs.FileBlock

		if err := readFileBlockBrowser(file, sb, blockIndex, &fileBlock); err != nil {
			return nil, err
		}

		take := blockSize
		if take > remaining {
			take = remaining
		}

		result = append(result, fileBlock.BContent[:take]...)
		remaining -= take
	}

	return result, nil
}

func readFileBlockBrowser(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FileBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo leer el bloque archivo %d: %w", blockIndex, err)
	}

	return nil
}

func inodeTypeTextBrowser(inodeType byte) string {
	switch inodeType {
	case '0':
		return "folder"
	case '1':
		return "file"
	default:
		return "unknown"
	}
}

func permissionsTextBrowser(permission [3]byte) string {
	result := make([]byte, 3)

	for i := 0; i < 3; i++ {
		if permission[i] >= '0' && permission[i] <= '7' {
			result[i] = permission[i]
		} else {
			result[i] = permission[i] + '0'
		}
	}

	return string(result)
}

func buildChildPathBrowser(parent string, name string) string {
	parent = cleanFSPathP2(parent)

	if parent == "/" {
		return "/" + name
	}

	return pathpkg.Clean(parent + "/" + name)
}
