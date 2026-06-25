package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func CopyPath(file *os.File, partitionStart int32, sourceRoute string, destinationRoute string, uid int32, gid int32, username string) error {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return err
	}

	sourceRoute = cleanFSPathP2(sourceRoute)
	destinationRoute = cleanFSPathP2(destinationRoute)

	if sourceRoute == "/" {
		return fmt.Errorf("no se permite copiar la carpeta raíz completa")
	}

	sourceIndex, err := findInodeIndexByPathP2(file, sb, sourceRoute)
	if err != nil {
		return err
	}

	sourceInode, err := readInodeP2(file, sb, sourceIndex)
	if err != nil {
		return err
	}

	if !hasReadPermissionP2(sourceInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de lectura sobre la ruta origen")
	}

	destinationIndex, err := findInodeIndexByPathP2(file, sb, destinationRoute)
	if err != nil {
		return err
	}

	destinationInode, err := readInodeP2(file, sb, destinationIndex)
	if err != nil {
		return err
	}

	if destinationInode.IType != '0' {
		return fmt.Errorf("-destino debe ser una carpeta")
	}

	if !hasWritePermissionP2(destinationInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la carpeta destino")
	}

	sourceName := pathpkg.Base(sourceRoute)

	if sourceName == "." || sourceName == "/" || sourceName == "" {
		return fmt.Errorf("nombre de origen inválido")
	}

	if len([]byte(sourceName)) > 12 {
		return fmt.Errorf("el nombre del origen excede los 12 caracteres permitidos")
	}

	exists, err := folderEntryNameExistsP2(file, sb, destinationInode, sourceName)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("ya existe un archivo o carpeta con el nombre %s en el destino", sourceName)
	}

	_, err = copyInodeRecursiveP2(
		file,
		&sb,
		partitionStart,
		sourceIndex,
		destinationIndex,
		sourceName,
		uid,
		gid,
		username,
		true,
	)

	if err != nil {
		return err
	}

	if err := recalculateAndWriteSuperBlockP2(file, &sb, partitionStart); err != nil {
		return err
	}

	return nil
}

func copyInodeRecursiveP2(
	file *os.File,
	sb *structs.SuperBlock,
	partitionStart int32,
	sourceIndex int32,
	destinationParentIndex int32,
	newName string,
	uid int32,
	gid int32,
	username string,
	strictPermission bool,
) (int32, error) {
	sourceInode, err := readInodeP2(file, *sb, sourceIndex)
	if err != nil {
		return -1, err
	}

	if !hasReadPermissionP2(sourceInode, uid, gid, username) {
		if strictPermission {
			return -1, fmt.Errorf("no tiene permiso de lectura sobre %s", newName)
		}

		fmt.Println("Advertencia: no se copió por falta de permiso de lectura:", newName)
		return -1, nil
	}

	newName = strings.TrimSpace(newName)

	if newName == "" {
		return -1, fmt.Errorf("nombre vacío al copiar")
	}

	if len([]byte(newName)) > 12 {
		return -1, fmt.Errorf("el nombre %s excede los 12 caracteres permitidos", newName)
	}

	if sourceInode.IType == '1' {
		content, err := readFileContentFromInodeCopyP2(file, *sb, sourceInode)
		if err != nil {
			return -1, err
		}

		return createFileCopyP2(
			file,
			sb,
			destinationParentIndex,
			newName,
			sourceInode,
			content,
			uid,
			gid,
		)
	}

	if sourceInode.IType == '0' {
		newFolderIndex, err := createDirectoryCopyP2(
			file,
			sb,
			destinationParentIndex,
			newName,
			sourceInode,
			uid,
			gid,
		)

		if err != nil {
			return -1, err
		}

		entries, err := listFolderEntriesP2(file, *sb, sourceInode)
		if err != nil {
			return -1, err
		}

		for _, entry := range entries {
			if entry.Name == "." || entry.Name == ".." {
				continue
			}

			_, err := copyInodeRecursiveP2(
				file,
				sb,
				partitionStart,
				entry.InodeIndex,
				newFolderIndex,
				entry.Name,
				uid,
				gid,
				username,
				false,
			)

			if err != nil {
				return -1, err
			}
		}

		return newFolderIndex, nil
	}

	return -1, fmt.Errorf("tipo de inodo desconocido")
}

func createDirectoryCopyP2(
	file *os.File,
	sb *structs.SuperBlock,
	destinationParentIndex int32,
	newName string,
	sourceInode structs.Inode,
	uid int32,
	gid int32,
) (int32, error) {
	newInodeIndex, err := allocateInodeCopyP2(file, sb)
	if err != nil {
		return -1, err
	}

	newBlockIndex, err := allocateBlockP2(file, sb)
	if err != nil {
		return -1, err
	}

	folderBlock := structs.NewFolderBlock()
	folderBlock.BContent[0].BName = stringToFixed12P2(".")
	folderBlock.BContent[0].BInodo = newInodeIndex
	folderBlock.BContent[1].BName = stringToFixed12P2("..")
	folderBlock.BContent[1].BInodo = destinationParentIndex

	if err := writeFolderBlockP2(file, *sb, newBlockIndex, &folderBlock); err != nil {
		return -1, err
	}

	newInode := structs.NewEmptyInode()
	newInode.IUid = uid
	newInode.IGid = gid
	newInode.ISize = 0
	newInode.IAtime = currentDateBytesP2()
	newInode.ICtime = currentDateBytesP2()
	newInode.IMtime = currentDateBytesP2()
	newInode.IType = '0'
	newInode.IPerm = sourceInode.IPerm
	newInode.IBlock[0] = newBlockIndex

	if err := writeInodeP2(file, *sb, newInodeIndex, &newInode); err != nil {
		return -1, err
	}

	if err := addEntryToFolderCopyP2(file, sb, destinationParentIndex, newName, newInodeIndex); err != nil {
		return -1, err
	}

	return newInodeIndex, nil
}

func createFileCopyP2(
	file *os.File,
	sb *structs.SuperBlock,
	destinationParentIndex int32,
	newName string,
	sourceInode structs.Inode,
	content []byte,
	uid int32,
	gid int32,
) (int32, error) {
	newInodeIndex, err := allocateInodeCopyP2(file, sb)
	if err != nil {
		return -1, err
	}

	blockSize := int(sb.SBlockSize)
	if blockSize <= 0 {
		blockSize = 64
	}

	blocksNeeded := 0
	if len(content) > 0 {
		blocksNeeded = (len(content) + blockSize - 1) / blockSize
	}

	if blocksNeeded > 12 {
		return -1, fmt.Errorf("el archivo excede los 12 bloques directos soportados por esta implementación")
	}

	newInode := structs.NewEmptyInode()
	newInode.IUid = uid
	newInode.IGid = gid
	newInode.ISize = int32(len(content))
	newInode.IAtime = currentDateBytesP2()
	newInode.ICtime = currentDateBytesP2()
	newInode.IMtime = currentDateBytesP2()
	newInode.IType = '1'
	newInode.IPerm = sourceInode.IPerm

	for i := 0; i < blocksNeeded; i++ {
		blockIndex, err := allocateBlockP2(file, sb)
		if err != nil {
			return -1, err
		}

		start := i * blockSize
		end := start + blockSize

		if end > len(content) {
			end = len(content)
		}

		var fileBlock structs.FileBlock
		copy(fileBlock.BContent[:], content[start:end])

		if err := writeFileBlockCopyP2(file, *sb, blockIndex, &fileBlock); err != nil {
			return -1, err
		}

		newInode.IBlock[i] = blockIndex
	}

	if err := writeInodeP2(file, *sb, newInodeIndex, &newInode); err != nil {
		return -1, err
	}

	if err := addEntryToFolderCopyP2(file, sb, destinationParentIndex, newName, newInodeIndex); err != nil {
		return -1, err
	}

	return newInodeIndex, nil
}

func addEntryToFolderCopyP2(
	file *os.File,
	sb *structs.SuperBlock,
	folderInodeIndex int32,
	name string,
	childInodeIndex int32,
) error {
	folderInode, err := readInodeP2(file, *sb, folderInodeIndex)
	if err != nil {
		return err
	}

	if folderInode.IType != '0' {
		return fmt.Errorf("el destino no es una carpeta")
	}

	exists, err := folderEntryNameExistsP2(file, *sb, folderInode, name)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("ya existe un archivo o carpeta con el nombre: %s", name)
	}

	for i := 0; i < 12; i++ {
		blockIndex := folderInode.IBlock[i]

		if blockIndex == -1 {
			newBlockIndex, err := allocateBlockP2(file, sb)
			if err != nil {
				return err
			}

			newFolderBlock := structs.NewFolderBlock()
			newFolderBlock.BContent[0].BName = stringToFixed12P2(name)
			newFolderBlock.BContent[0].BInodo = childInodeIndex

			if err := writeFolderBlockP2(file, *sb, newBlockIndex, &newFolderBlock); err != nil {
				return err
			}

			folderInode.IBlock[i] = newBlockIndex
			folderInode.IMtime = currentDateBytesP2()

			return writeInodeP2(file, *sb, folderInodeIndex, &folderInode)
		}

		var folderBlock structs.FolderBlock

		if err := readFolderBlockP2(file, *sb, blockIndex, &folderBlock); err != nil {
			return err
		}

		for j := 0; j < 4; j++ {
			if folderBlock.BContent[j].BInodo == -1 {
				folderBlock.BContent[j].BName = stringToFixed12P2(name)
				folderBlock.BContent[j].BInodo = childInodeIndex

				if err := writeFolderBlockP2(file, *sb, blockIndex, &folderBlock); err != nil {
					return err
				}

				folderInode.IMtime = currentDateBytesP2()

				return writeInodeP2(file, *sb, folderInodeIndex, &folderInode)
			}
		}
	}

	return fmt.Errorf("no hay espacio en la carpeta destino para agregar más entradas")
}

func allocateInodeCopyP2(file *os.File, sb *structs.SuperBlock) (int32, error) {
	bitmap, err := readBitmapP2(file, int64(sb.SBmInodeStart), int(sb.SInodesCount))
	if err != nil {
		return -1, err
	}

	for i, value := range bitmap {
		if isBitmapFreeP2(value) {
			if err := setBitmapValueP2(file, int64(sb.SBmInodeStart), int32(i), 1); err != nil {
				return -1, err
			}

			return int32(i), nil
		}
	}

	return -1, fmt.Errorf("no hay inodos libres disponibles")
}

func readFileContentFromInodeCopyP2(file *os.File, sb structs.SuperBlock, inode structs.Inode) ([]byte, error) {
	if inode.IType != '1' {
		return nil, fmt.Errorf("el inodo no es un archivo")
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

		if err := readFileBlockCopyP2(file, sb, blockIndex, &fileBlock); err != nil {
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

func readFileBlockCopyP2(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FileBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo leer el bloque archivo %d: %w", blockIndex, err)
	}

	return nil
}

func writeFileBlockCopyP2(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FileBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.WriteStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo escribir el bloque archivo %d: %w", blockIndex, err)
	}

	return nil
}
