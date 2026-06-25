package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"
	"time"

	"proyecto1/structs"
	"proyecto1/utils"
)

const (
	readBitP2  = 4
	writeBitP2 = 2
)

type folderEntryLocationP2 struct {
	InodeIndex int32
	BlockIndex int32
	EntryIndex int
	Name       string
}

func RemovePath(file *os.File, partitionStart int32, route string, uid int32, gid int32, username string) error {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return err
	}

	route = cleanFSPathP2(route)

	if route == "/" {
		return fmt.Errorf("no se puede eliminar la carpeta raíz")
	}

	parentPath, targetName, err := splitParentPathP2(route)
	if err != nil {
		return err
	}

	parentIndex, err := findInodeIndexByPathP2(file, sb, parentPath)
	if err != nil {
		return err
	}

	parentInode, err := readInodeP2(file, sb, parentIndex)
	if err != nil {
		return err
	}

	entry, found, err := findEntryInFolderP2(file, sb, parentInode, targetName)
	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("no existe la ruta: %s", route)
	}

	targetInode, err := readInodeP2(file, sb, entry.InodeIndex)
	if err != nil {
		return err
	}

	if !hasWritePermissionP2(parentInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la carpeta padre")
	}

	if !hasWritePermissionP2(targetInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la ruta a eliminar")
	}

	if err := validateRemoveRecursiveP2(file, sb, entry.InodeIndex, uid, gid, username); err != nil {
		return err
	}

	if err := removeRecursiveP2(file, &sb, entry.InodeIndex); err != nil {
		return err
	}

	if err := clearFolderEntryP2(file, sb, entry); err != nil {
		return err
	}

	parentInode.IMtime = currentDateBytesP2()

	if err := writeInodeP2(file, sb, parentIndex, &parentInode); err != nil {
		return err
	}

	if err := recalculateAndWriteSuperBlockP2(file, &sb, partitionStart); err != nil {
		return err
	}

	return nil
}

func EditFileContent(file *os.File, partitionStart int32, route string, externalContentPath string, uid int32, gid int32, username string) error {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return err
	}

	route = cleanFSPathP2(route)

	content, err := os.ReadFile(externalContentPath)
	if err != nil {
		return fmt.Errorf("no se pudo leer el archivo externo de contenido: %w", err)
	}

	inodeIndex, err := findInodeIndexByPathP2(file, sb, route)
	if err != nil {
		return err
	}

	inode, err := readInodeP2(file, sb, inodeIndex)
	if err != nil {
		return err
	}

	if inode.IType != '1' {
		return fmt.Errorf("edit solo puede modificar archivos")
	}

	if !hasReadPermissionP2(inode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de lectura sobre el archivo")
	}

	if !hasWritePermissionP2(inode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre el archivo")
	}

	if err := writeFileContentDirectP2(file, &sb, partitionStart, inodeIndex, content); err != nil {
		return err
	}

	return nil
}

func RenamePath(file *os.File, partitionStart int32, route string, newName string, uid int32, gid int32, username string) error {
	sb, err := ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return err
	}

	route = cleanFSPathP2(route)
	newName = strings.TrimSpace(newName)

	if route == "/" {
		return fmt.Errorf("no se puede renombrar la carpeta raíz")
	}

	if newName == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	if strings.Contains(newName, "/") {
		return fmt.Errorf("-name no debe contener /")
	}

	if newName == "." || newName == ".." {
		return fmt.Errorf("nombre inválido")
	}

	if len([]byte(newName)) > 12 {
		return fmt.Errorf("-name no puede tener más de 12 caracteres")
	}

	parentPath, oldName, err := splitParentPathP2(route)
	if err != nil {
		return err
	}

	parentIndex, err := findInodeIndexByPathP2(file, sb, parentPath)
	if err != nil {
		return err
	}

	parentInode, err := readInodeP2(file, sb, parentIndex)
	if err != nil {
		return err
	}

	entry, found, err := findEntryInFolderP2(file, sb, parentInode, oldName)
	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("no existe la ruta: %s", route)
	}

	targetInode, err := readInodeP2(file, sb, entry.InodeIndex)
	if err != nil {
		return err
	}

	if !hasWritePermissionP2(targetInode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura sobre la ruta a renombrar")
	}

	if exists, err := folderEntryNameExistsP2(file, sb, parentInode, newName); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("ya existe un archivo o carpeta con el nombre: %s", newName)
	}

	if err := renameFolderEntryP2(file, sb, entry, newName); err != nil {
		return err
	}

	parentInode.IMtime = currentDateBytesP2()
	targetInode.IMtime = currentDateBytesP2()

	if err := writeInodeP2(file, sb, parentIndex, &parentInode); err != nil {
		return err
	}

	if err := writeInodeP2(file, sb, entry.InodeIndex, &targetInode); err != nil {
		return err
	}

	return nil
}

func cleanFSPathP2(route string) string {
	route = strings.TrimSpace(route)

	if route == "" {
		return "/"
	}

	if !strings.HasPrefix(route, "/") {
		route = "/" + route
	}

	return pathpkg.Clean(route)
}

func splitParentPathP2(route string) (string, string, error) {
	route = cleanFSPathP2(route)

	if route == "/" {
		return "", "", fmt.Errorf("la ruta raíz no tiene padre")
	}

	parent := pathpkg.Dir(route)
	base := pathpkg.Base(route)

	if base == "." || base == "/" || base == "" {
		return "", "", fmt.Errorf("ruta inválida")
	}

	return parent, base, nil
}

func findInodeIndexByPathP2(file *os.File, sb structs.SuperBlock, route string) (int32, error) {
	route = cleanFSPathP2(route)

	if route == "/" {
		return 0, nil
	}

	parts := strings.Split(strings.Trim(route, "/"), "/")
	currentIndex := int32(0)

	for _, part := range parts {
		currentInode, err := readInodeP2(file, sb, currentIndex)
		if err != nil {
			return -1, err
		}

		if currentInode.IType != '0' {
			return -1, fmt.Errorf("la ruta contiene un archivo intermedio: %s", part)
		}

		entry, found, err := findEntryInFolderP2(file, sb, currentInode, part)
		if err != nil {
			return -1, err
		}

		if !found {
			return -1, fmt.Errorf("no existe la ruta: %s", route)
		}

		currentIndex = entry.InodeIndex
	}

	return currentIndex, nil
}

func findEntryInFolderP2(file *os.File, sb structs.SuperBlock, folderInode structs.Inode, name string) (folderEntryLocationP2, bool, error) {
	if folderInode.IType != '0' {
		return folderEntryLocationP2{}, false, fmt.Errorf("el inodo no es una carpeta")
	}

	for i := 0; i < 12; i++ {
		blockIndex := folderInode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		var folderBlock structs.FolderBlock

		if err := readFolderBlockP2(file, sb, blockIndex, &folderBlock); err != nil {
			return folderEntryLocationP2{}, false, err
		}

		for j, content := range folderBlock.BContent {
			if content.BInodo == -1 {
				continue
			}

			entryName := fixed12ToStringP2(content.BName)

			if strings.EqualFold(entryName, name) {
				return folderEntryLocationP2{
					InodeIndex: content.BInodo,
					BlockIndex: blockIndex,
					EntryIndex: j,
					Name:       entryName,
				}, true, nil
			}
		}
	}

	return folderEntryLocationP2{}, false, nil
}

func folderEntryNameExistsP2(file *os.File, sb structs.SuperBlock, folderInode structs.Inode, name string) (bool, error) {
	_, found, err := findEntryInFolderP2(file, sb, folderInode, name)
	return found, err
}

func clearFolderEntryP2(file *os.File, sb structs.SuperBlock, entry folderEntryLocationP2) error {
	var folderBlock structs.FolderBlock

	if err := readFolderBlockP2(file, sb, entry.BlockIndex, &folderBlock); err != nil {
		return err
	}

	folderBlock.BContent[entry.EntryIndex].BName = [12]byte{}
	folderBlock.BContent[entry.EntryIndex].BInodo = -1

	return writeFolderBlockP2(file, sb, entry.BlockIndex, &folderBlock)
}

func renameFolderEntryP2(file *os.File, sb structs.SuperBlock, entry folderEntryLocationP2, newName string) error {
	var folderBlock structs.FolderBlock

	if err := readFolderBlockP2(file, sb, entry.BlockIndex, &folderBlock); err != nil {
		return err
	}

	folderBlock.BContent[entry.EntryIndex].BName = stringToFixed12P2(newName)

	return writeFolderBlockP2(file, sb, entry.BlockIndex, &folderBlock)
}

func validateRemoveRecursiveP2(file *os.File, sb structs.SuperBlock, inodeIndex int32, uid int32, gid int32, username string) error {
	inode, err := readInodeP2(file, sb, inodeIndex)
	if err != nil {
		return err
	}

	if !hasWritePermissionP2(inode, uid, gid, username) {
		return fmt.Errorf("no tiene permiso de escritura para eliminar una ruta interna")
	}

	if inode.IType != '0' {
		return nil
	}

	entries, err := listFolderEntriesP2(file, sb, inode)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.Name == "." || entry.Name == ".." {
			continue
		}

		if err := validateRemoveRecursiveP2(file, sb, entry.InodeIndex, uid, gid, username); err != nil {
			return err
		}
	}

	return nil
}

func removeRecursiveP2(file *os.File, sb *structs.SuperBlock, inodeIndex int32) error {
	inode, err := readInodeP2(file, *sb, inodeIndex)
	if err != nil {
		return err
	}

	if inode.IType == '0' {
		entries, err := listFolderEntriesP2(file, *sb, inode)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if entry.Name == "." || entry.Name == ".." {
				continue
			}

			if err := removeRecursiveP2(file, sb, entry.InodeIndex); err != nil {
				return err
			}
		}
	}

	for i := 0; i < len(inode.IBlock); i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if err := setBitmapValueP2(file, int64(sb.SBmBlockStart), blockIndex, 0); err != nil {
			return err
		}

		inode.IBlock[i] = -1
	}

	if err := setBitmapValueP2(file, int64(sb.SBmInodeStart), inodeIndex, 0); err != nil {
		return err
	}

	emptyInode := structs.NewEmptyInode()

	if err := writeInodeP2(file, *sb, inodeIndex, &emptyInode); err != nil {
		return err
	}

	return nil
}

func listFolderEntriesP2(file *os.File, sb structs.SuperBlock, folderInode structs.Inode) ([]folderEntryLocationP2, error) {
	var entries []folderEntryLocationP2

	if folderInode.IType != '0' {
		return entries, nil
	}

	for i := 0; i < 12; i++ {
		blockIndex := folderInode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		var folderBlock structs.FolderBlock

		if err := readFolderBlockP2(file, sb, blockIndex, &folderBlock); err != nil {
			return nil, err
		}

		for j, content := range folderBlock.BContent {
			if content.BInodo == -1 {
				continue
			}

			name := fixed12ToStringP2(content.BName)

			if name == "" {
				continue
			}

			entries = append(entries, folderEntryLocationP2{
				InodeIndex: content.BInodo,
				BlockIndex: blockIndex,
				EntryIndex: j,
				Name:       name,
			})
		}
	}

	return entries, nil
}

func writeFileContentDirectP2(file *os.File, sb *structs.SuperBlock, partitionStart int32, inodeIndex int32, content []byte) error {
	inode, err := readInodeP2(file, *sb, inodeIndex)
	if err != nil {
		return err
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
		return fmt.Errorf("el contenido excede los 12 bloques directos soportados por esta implementación")
	}

	for i := 0; i < 12; i++ {
		if inode.IBlock[i] != -1 {
			if err := setBitmapValueP2(file, int64(sb.SBmBlockStart), inode.IBlock[i], 0); err != nil {
				return err
			}

			inode.IBlock[i] = -1
		}
	}

	for i := 0; i < blocksNeeded; i++ {
		blockIndex, err := allocateBlockP2(file, sb)
		if err != nil {
			return err
		}

		start := i * blockSize
		end := start + blockSize

		if end > len(content) {
			end = len(content)
		}

		var fileBlock structs.FileBlock
		copy(fileBlock.BContent[:], content[start:end])

		if err := writeFileBlockP2(file, *sb, blockIndex, &fileBlock); err != nil {
			return err
		}

		inode.IBlock[i] = blockIndex
	}

	inode.ISize = int32(len(content))
	inode.IMtime = currentDateBytesP2()

	if err := writeInodeP2(file, *sb, inodeIndex, &inode); err != nil {
		return err
	}

	return recalculateAndWriteSuperBlockP2(file, sb, partitionStart)
}

func allocateBlockP2(file *os.File, sb *structs.SuperBlock) (int32, error) {
	bitmap, err := readBitmapP2(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return -1, err
	}

	for i, value := range bitmap {
		if isBitmapFreeP2(value) {
			if err := setBitmapValueP2(file, int64(sb.SBmBlockStart), int32(i), 1); err != nil {
				return -1, err
			}

			return int32(i), nil
		}
	}

	return -1, fmt.Errorf("no hay bloques libres disponibles")
}

func recalculateAndWriteSuperBlockP2(file *os.File, sb *structs.SuperBlock, partitionStart int32) error {
	inodeBitmap, err := readBitmapP2(file, int64(sb.SBmInodeStart), int(sb.SInodesCount))
	if err != nil {
		return err
	}

	blockBitmap, err := readBitmapP2(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return err
	}

	sb.SFreeInodesCount = int32(countFreeBitmapP2(inodeBitmap))
	sb.SFreeBlocksCount = int32(countFreeBitmapP2(blockBitmap))
	sb.SFirstIno = int32(firstFreeBitmapIndexP2(inodeBitmap))
	sb.SFirstBlo = int32(firstFreeBitmapIndexP2(blockBitmap))

	return utils.WriteStruct(file, int64(partitionStart), sb)
}

func countFreeBitmapP2(bitmap []byte) int {
	count := 0

	for _, value := range bitmap {
		if isBitmapFreeP2(value) {
			count++
		}
	}

	return count
}

func firstFreeBitmapIndexP2(bitmap []byte) int {
	for i, value := range bitmap {
		if isBitmapFreeP2(value) {
			return i
		}
	}

	return -1
}

func isBitmapFreeP2(value byte) bool {
	return value == 0 || value == '0'
}

func readBitmapP2(file *os.File, start int64, count int) ([]byte, error) {
	bitmap := make([]byte, count)

	if _, err := file.Seek(start, 0); err != nil {
		return nil, err
	}

	if _, err := file.Read(bitmap); err != nil {
		return nil, err
	}

	return bitmap, nil
}

func setBitmapValueP2(file *os.File, start int64, index int32, value byte) error {
	if index < 0 {
		return fmt.Errorf("índice de bitmap inválido")
	}

	if _, err := file.Seek(start+int64(index), 0); err != nil {
		return err
	}

	_, err := file.Write([]byte{value})
	return err
}

func readInodeP2(file *os.File, sb structs.SuperBlock, inodeIndex int32) (structs.Inode, error) {
	var inode structs.Inode

	if inodeIndex < 0 || inodeIndex >= sb.SInodesCount {
		return inode, fmt.Errorf("índice de inodo fuera de rango")
	}

	offset := int64(sb.SInodeStart) + int64(inodeIndex)*int64(sb.SInodeSize)

	if err := utils.ReadStruct(file, offset, &inode); err != nil {
		return inode, fmt.Errorf("no se pudo leer el inodo %d: %w", inodeIndex, err)
	}

	return inode, nil
}

func writeInodeP2(file *os.File, sb structs.SuperBlock, inodeIndex int32, inode *structs.Inode) error {
	if inodeIndex < 0 || inodeIndex >= sb.SInodesCount {
		return fmt.Errorf("índice de inodo fuera de rango")
	}

	offset := int64(sb.SInodeStart) + int64(inodeIndex)*int64(sb.SInodeSize)

	if err := utils.WriteStruct(file, offset, inode); err != nil {
		return fmt.Errorf("no se pudo escribir el inodo %d: %w", inodeIndex, err)
	}

	return nil
}

func readFolderBlockP2(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FolderBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo leer el bloque carpeta %d: %w", blockIndex, err)
	}

	return nil
}

func writeFolderBlockP2(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FolderBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.WriteStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo escribir el bloque carpeta %d: %w", blockIndex, err)
	}

	return nil
}

func writeFileBlockP2(file *os.File, sb structs.SuperBlock, blockIndex int32, block *structs.FileBlock) error {
	if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
		return fmt.Errorf("índice de bloque fuera de rango")
	}

	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.WriteStruct(file, offset, block); err != nil {
		return fmt.Errorf("no se pudo escribir el bloque archivo %d: %w", blockIndex, err)
	}

	return nil
}

func fixed12ToStringP2(data [12]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func stringToFixed12P2(text string) [12]byte {
	var result [12]byte
	copy(result[:], []byte(text))
	return result
}

func hasReadPermissionP2(inode structs.Inode, uid int32, gid int32, username string) bool {
	return hasPermissionP2(inode, uid, gid, username, readBitP2)
}

func hasWritePermissionP2(inode structs.Inode, uid int32, gid int32, username string) bool {
	return hasPermissionP2(inode, uid, gid, username, writeBitP2)
}

func hasPermissionP2(inode structs.Inode, uid int32, gid int32, username string, permissionBit int) bool {
	if username == "root" {
		return true
	}

	permissionIndex := 2

	if inode.IUid == uid {
		permissionIndex = 0
	} else if inode.IGid == gid {
		permissionIndex = 1
	}

	permissionValue := permissionDigitP2(inode.IPerm[permissionIndex])

	return permissionValue&permissionBit != 0
}

func permissionDigitP2(value byte) int {
	if value >= '0' && value <= '7' {
		return int(value - '0')
	}

	return int(value)
}

func currentDateBytesP2() [20]byte {
	var result [20]byte
	copy(result[:], time.Now().Format("2006-01-02 15:04:05"))
	return result
}
