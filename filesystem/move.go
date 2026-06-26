package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/structs"
)

func MovePath(file *os.File, partitionStart int32, sourceRoute string, destinationRoute string, uid int32, gid int32, username string) error {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return err
	}

	sourceRoute = cleanFSPathP2(sourceRoute)
	destinationRoute = cleanFSPathP2(destinationRoute)

	if sourceRoute == "/" {
		return fmt.Errorf("no se puede mover la carpeta raíz")
	}

	if sourceRoute == destinationRoute {
		return fmt.Errorf("la ruta origen y destino no pueden ser iguales")
	}

	sourceParentPath, sourceName, err := splitParentPathP2(sourceRoute)
	if err != nil {
		return err
	}

	if sourceName == "." || sourceName == ".." || sourceName == "/" || sourceName == "" {
		return fmt.Errorf("nombre de origen inválido")
	}

	if len([]byte(sourceName)) > 12 {
		return fmt.Errorf("el nombre del origen excede los 12 caracteres permitidos")
	}

	sourceParentIndex, err := findInodeIndexByPathP2(file, sb, sourceParentPath)
	if err != nil {
		return err
	}

	sourceParentInode, err := readInodeP2(file, sb, sourceParentIndex)
	if err != nil {
		return err
	}

	sourceEntry, found, err := findEntryInFolderP2(file, sb, sourceParentInode, sourceName)
	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("no existe la ruta origen: %s", sourceRoute)
	}

	sourceInode, err := readInodeP2(file, sb, sourceEntry.InodeIndex)
	if err != nil {
		return err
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

	if sourceParentIndex == destinationIndex {
		return fmt.Errorf("el origen ya se encuentra dentro de la carpeta destino")
	}

	if sourceInode.IType == '0' {
		if isDestinationInsideSourceMoveP2(sourceRoute, destinationRoute) {
			return fmt.Errorf("no se puede mover una carpeta dentro de sí misma o dentro de uno de sus hijos")
		}
	}

	if !hasWritePermissionP2(sourceInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la ruta origen")
	}

	if !hasWritePermissionP2(destinationInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la carpeta destino")
	}

	exists, err := folderEntryNameExistsP2(file, sb, destinationInode, sourceName)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("ya existe un archivo o carpeta con el nombre %s en el destino", sourceName)
	}

	// Mover en la misma partición:
	// 1. Se agrega la entrada en la carpeta destino apuntando al mismo inodo.
	// 2. Se elimina la entrada del padre anterior.
	// 3. Si es carpeta, se actualiza la entrada "..".
	if err := addEntryToFolderCopyP2(file, &sb, destinationIndex, sourceName, sourceEntry.InodeIndex); err != nil {
		return err
	}

	if err := clearFolderEntryP2(file, sb, sourceEntry); err != nil {
		return err
	}

	if sourceInode.IType == '0' {
		if err := updateParentReferenceMoveP2(file, sb, sourceEntry.InodeIndex, destinationIndex); err != nil {
			return err
		}
	}

	sourceParentInode.IMtime = currentDateBytesP2()
	destinationInode.IMtime = currentDateBytesP2()
	sourceInode.IMtime = currentDateBytesP2()

	if err := writeInodeP2(file, sb, sourceParentIndex, &sourceParentInode); err != nil {
		return err
	}

	if err := writeInodeP2(file, sb, destinationIndex, &destinationInode); err != nil {
		return err
	}

	if err := writeInodeP2(file, sb, sourceEntry.InodeIndex, &sourceInode); err != nil {
		return err
	}

	return nil
}

func isDestinationInsideSourceMoveP2(sourceRoute string, destinationRoute string) bool {
	sourceRoute = cleanFSPathP2(sourceRoute)
	destinationRoute = cleanFSPathP2(destinationRoute)

	if destinationRoute == sourceRoute {
		return true
	}

	return strings.HasPrefix(destinationRoute, sourceRoute+"/")
}

func updateParentReferenceMoveP2(file *os.File, sb structs.SuperBlock, folderInodeIndex int32, newParentIndex int32) error {
	folderInode, err := readInodeP2(file, sb, folderInodeIndex)
	if err != nil {
		return err
	}

	if folderInode.IType != '0' {
		return nil
	}

	for i := 0; i < 12; i++ {
		blockIndex := folderInode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		var folderBlock structs.FolderBlock

		if err := readFolderBlockP2(file, sb, blockIndex, &folderBlock); err != nil {
			return err
		}

		for j := 0; j < 4; j++ {
			entryName := fixed12ToStringP2(folderBlock.BContent[j].BName)

			if entryName == ".." {
				folderBlock.BContent[j].BInodo = newParentIndex

				if err := writeFolderBlockP2(file, sb, blockIndex, &folderBlock); err != nil {
					return err
				}

				return nil
			}
		}
	}

	return fmt.Errorf("no se encontró la referencia '..' de la carpeta movida")
}

func getMovedNameP2(route string) string {
	route = cleanFSPathP2(route)

	return pathpkg.Base(route)
}
