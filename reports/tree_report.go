package reports

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func GenerateTREEReport(diskPath string, outputPath string, partitionStart int32) (string, string, error) {
	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var sb structs.SuperBlock

	if err := utils.ReadStruct(file, int64(partitionStart), &sb); err != nil {
		return "", "", fmt.Errorf("no se pudo leer el SuperBloque: %w", err)
	}

	if sb.SMagic != 0xEF53 {
		return "", "", fmt.Errorf("la partición no está formateada como EXT2 o no contiene un SuperBloque válido")
	}

	dotContent, err := buildTREEDot(file, sb, diskPath, partitionStart)
	if err != nil {
		return "", "", err
	}

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func buildTREEDot(file *os.File, sb structs.SuperBlock, diskPath string, partitionStart int32) (string, error) {
	var builder strings.Builder

	builder.WriteString("digraph TREEReport {\n")
	builder.WriteString("  graph [rankdir=LR, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n")
	builder.WriteString("  edge [color=\"#1F4E79\"];\n\n")

	builder.WriteString("  title [label=<\n")
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"8\">\n")
	builder.WriteString(titleRow("REPORTE TREE - SISTEMA EXT2", 2))
	builder.WriteString(row("Disco", diskPath))
	builder.WriteString(row("Inicio partición", fmt.Sprintf("%d", partitionStart)))
	builder.WriteString(row("Raíz", "Inodo 0"))
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	visitedInodes := make(map[int32]bool)
	visitedBlocks := make(map[int32]bool)

	if err := appendInodeTree(
		file,
		sb,
		0,
		"title",
		"root",
		&builder,
		visitedInodes,
		visitedBlocks,
	); err != nil {
		return "", err
	}

	builder.WriteString("}\n")

	return builder.String(), nil
}

func appendInodeTree(
	file *os.File,
	sb structs.SuperBlock,
	inodeIndex int32,
	parentNode string,
	edgeLabel string,
	builder *strings.Builder,
	visitedInodes map[int32]bool,
	visitedBlocks map[int32]bool,
) error {
	if inodeIndex < 0 || inodeIndex >= sb.SInodesCount {
		return fmt.Errorf("inodo fuera de rango: %d", inodeIndex)
	}

	inodeNode := treeInodeNodeName(inodeIndex)

	if parentNode != "" {
		builder.WriteString(fmt.Sprintf(
			"  %s -> %s [label=\"%s\"];\n",
			parentNode,
			inodeNode,
			escapeDOTLabelTree(edgeLabel),
		))
	}

	if visitedInodes[inodeIndex] {
		return nil
	}

	visitedInodes[inodeIndex] = true

	var inode structs.Inode

	inodeOffset := int64(sb.SInodeStart) + int64(inodeIndex)*int64(sb.SInodeSize)

	if err := utils.ReadStruct(file, inodeOffset, &inode); err != nil {
		return fmt.Errorf("no se pudo leer el inodo %d: %w", inodeIndex, err)
	}

	appendInodeNodeTree(builder, inodeIndex, inode, inodeOffset)

	for i := 0; i < 12; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return fmt.Errorf("bloque fuera de rango en inodo %d: %d", inodeIndex, blockIndex)
		}

		blockNode := treeBlockNodeName(blockIndex)

		builder.WriteString(fmt.Sprintf(
			"  %s -> %s [label=\"i_block[%d]\"];\n",
			inodeNode,
			blockNode,
			i,
		))

		if visitedBlocks[blockIndex] {
			continue
		}

		visitedBlocks[blockIndex] = true

		if inode.IType == '0' {
			folderBlock, err := appendFolderBlockNodeTree(file, sb, blockIndex, builder)
			if err != nil {
				return err
			}

			for _, content := range folderBlock.BContent {
				childName := fixed12ToStringTree(content.BName)

				if childName == "" {
					continue
				}

				if childName == "." || childName == ".." {
					continue
				}

				if content.BInodo == -1 {
					continue
				}

				if err := appendInodeTree(
					file,
					sb,
					content.BInodo,
					blockNode,
					childName,
					builder,
					visitedInodes,
					visitedBlocks,
				); err != nil {
					return err
				}
			}
		} else if inode.IType == '1' {
			if err := appendFileBlockNodeTree(file, sb, blockIndex, builder); err != nil {
				return err
			}
		} else {
			if err := appendUnknownBlockNodeTree(file, sb, blockIndex, builder); err != nil {
				return err
			}
		}
	}

	for i := 12; i < 15; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return fmt.Errorf("bloque apuntador fuera de rango en inodo %d: %d", inodeIndex, blockIndex)
		}

		blockNode := treeBlockNodeName(blockIndex)

		builder.WriteString(fmt.Sprintf(
			"  %s -> %s [label=\"i_block[%d]\"];\n",
			inodeNode,
			blockNode,
			i,
		))

		if visitedBlocks[blockIndex] {
			continue
		}

		visitedBlocks[blockIndex] = true

		if err := appendPointerBlockNodeTree(file, sb, blockIndex, builder); err != nil {
			return err
		}
	}

	return nil
}

func appendInodeNodeTree(builder *strings.Builder, inodeIndex int32, inode structs.Inode, inodeOffset int64) {
	nodeName := treeInodeNodeName(inodeIndex)

	builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow(fmt.Sprintf("INODO %d", inodeIndex), 2))
	builder.WriteString(row("Posición byte", fmt.Sprintf("%d", inodeOffset)))
	builder.WriteString(row("i_uid", fmt.Sprintf("%d", inode.IUid)))
	builder.WriteString(row("i_gid", fmt.Sprintf("%d", inode.IGid)))
	builder.WriteString(row("i_s", fmt.Sprintf("%d bytes", inode.ISize)))
	builder.WriteString(row("i_atime", bytes20ToString(inode.IAtime)))
	builder.WriteString(row("i_ctime", bytes20ToString(inode.ICtime)))
	builder.WriteString(row("i_mtime", bytes20ToString(inode.IMtime)))
	builder.WriteString(row("i_type", inodeTypeToStringTree(inode.IType)))
	builder.WriteString(row("i_perm", inodePermToString(inode.IPerm)))
	builder.WriteString(row("i_block", inodeBlocksToStringTree(inode.IBlock)))
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")
}

func appendFolderBlockNodeTree(
	file *os.File,
	sb structs.SuperBlock,
	blockIndex int32,
	builder *strings.Builder,
) (structs.FolderBlock, error) {
	var folderBlock structs.FolderBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &folderBlock); err != nil {
		return folderBlock, fmt.Errorf("no se pudo leer el bloque de carpeta %d: %w", blockIndex, err)
	}

	nodeName := treeBlockNodeName(blockIndex)

	builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow(fmt.Sprintf("BLOQUE CARPETA %d", blockIndex), 2))
	builder.WriteString(row("Posición byte", fmt.Sprintf("%d", blockOffset)))

	for i, content := range folderBlock.BContent {
		builder.WriteString(row(
			fmt.Sprintf("b_content[%d].b_name", i),
			fixed12ToStringTree(content.BName),
		))

		builder.WriteString(row(
			fmt.Sprintf("b_content[%d].b_inodo", i),
			fmt.Sprintf("%d", content.BInodo),
		))
	}

	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	return folderBlock, nil
}

func appendFileBlockNodeTree(
	file *os.File,
	sb structs.SuperBlock,
	blockIndex int32,
	builder *strings.Builder,
) error {
	var fileBlock structs.FileBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &fileBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque de archivo %d: %w", blockIndex, err)
	}

	nodeName := treeBlockNodeName(blockIndex)

	builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow(fmt.Sprintf("BLOQUE ARCHIVO %d", blockIndex), 2))
	builder.WriteString(row("Posición byte", fmt.Sprintf("%d", blockOffset)))
	builder.WriteString(row("b_content", fileBlockContentToStringTree(fileBlock.BContent)))
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	return nil
}

func appendPointerBlockNodeTree(
	file *os.File,
	sb structs.SuperBlock,
	blockIndex int32,
	builder *strings.Builder,
) error {
	var pointerBlock structs.PointerBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &pointerBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque de apuntadores %d: %w", blockIndex, err)
	}

	nodeName := treeBlockNodeName(blockIndex)

	builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow(fmt.Sprintf("BLOQUE APUNTADORES %d", blockIndex), 2))
	builder.WriteString(row("Posición byte", fmt.Sprintf("%d", blockOffset)))

	for i, pointer := range pointerBlock.BPointers {
		builder.WriteString(row(
			fmt.Sprintf("b_pointers[%d]", i),
			fmt.Sprintf("%d", pointer),
		))
	}

	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	return nil
}

func appendUnknownBlockNodeTree(
	file *os.File,
	sb structs.SuperBlock,
	blockIndex int32,
	builder *strings.Builder,
) error {
	var rawBlock structs.FileBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &rawBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque desconocido %d: %w", blockIndex, err)
	}

	nodeName := treeBlockNodeName(blockIndex)

	builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow(fmt.Sprintf("BLOQUE DESCONOCIDO %d", blockIndex), 2))
	builder.WriteString(row("Posición byte", fmt.Sprintf("%d", blockOffset)))
	builder.WriteString(row("Contenido", rawBlockToHexTree(rawBlock.BContent)))
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	return nil
}

func treeInodeNodeName(inodeIndex int32) string {
	return fmt.Sprintf("tree_inode_%d", inodeIndex)
}

func treeBlockNodeName(blockIndex int32) string {
	return fmt.Sprintf("tree_block_%d", blockIndex)
}

func fixed12ToStringTree(data [12]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func inodeTypeToStringTree(value byte) string {
	switch value {
	case '0':
		return "0 - Carpeta"
	case '1':
		return "1 - Archivo"
	case 0:
		return ""
	default:
		return string(value)
	}
}

func inodeBlocksToStringTree(blocks [15]int32) string {
	var parts []string

	for i, block := range blocks {
		parts = append(parts, fmt.Sprintf("%d:%d", i, block))
	}

	return strings.Join(parts, " | ")
}

func fileBlockContentToStringTree(data [64]byte) string {
	n := len(data)

	for n > 0 && data[n-1] == 0 {
		n--
	}

	if n == 0 {
		return ""
	}

	text := string(data[:n])
	text = strings.ReplaceAll(text, "\n", "\\n")
	text = strings.ReplaceAll(text, "\r", "\\r")
	text = strings.ReplaceAll(text, "\t", "\\t")

	return text
}

func rawBlockToHexTree(data [64]byte) string {
	parts := make([]string, 0, len(data))

	for _, value := range data {
		parts = append(parts, fmt.Sprintf("%02X", value))
	}

	return strings.Join(parts, " ")
}

func escapeDOTLabelTree(text string) string {
	text = strings.ReplaceAll(text, "\\", "\\\\")
	text = strings.ReplaceAll(text, "\"", "\\\"")
	text = strings.ReplaceAll(text, "\n", "\\n")
	return text
}
