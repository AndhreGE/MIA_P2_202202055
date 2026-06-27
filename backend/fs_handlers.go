package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"proyecto1/disk"
	"proyecto1/filesystem"
)

type FSListResponse struct {
	ID        string                       `json:"id"`
	DiskPath  string                       `json:"diskPath"`
	Partition string                       `json:"partition"`
	Path      string                       `json:"path"`
	Inode     int32                        `json:"inode"`
	Type      string                       `json:"type"`
	Total     int                          `json:"total"`
	Entries   []filesystem.FileSystemEntry `json:"entries"`
}

type FSFileResponse struct {
	ID        string                       `json:"id"`
	DiskPath  string                       `json:"diskPath"`
	Partition string                       `json:"partition"`
	File      filesystem.FileContentResult `json:"file"`
}

func handleFSList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	id := strings.TrimSpace(r.URL.Query().Get("id"))
	route := strings.TrimSpace(r.URL.Query().Get("path"))

	if id == "" {
		writeError(w, http.StatusBadRequest, "el parámetro id es obligatorio")
		return
	}

	if route == "" {
		route = "/"
	}

	mounted, ok := disk.GetMountedPartitionByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no existe una partición montada con el id: %s", id))
		return
	}

	file, err := os.Open(mounted.Path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("no se pudo abrir el disco: %v", err))
		return
	}
	defer file.Close()

	listing, err := filesystem.ListDirectory(file, mounted.Start, route)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := FSListResponse{
		ID:        mounted.ID,
		DiskPath:  mounted.Path,
		Partition: mounted.Name,
		Path:      listing.Path,
		Inode:     listing.Inode,
		Type:      listing.Type,
		Total:     listing.Total,
		Entries:   listing.Entries,
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Directorio leído correctamente",
		Data:    response,
	})
}

func handleFSFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	id := strings.TrimSpace(r.URL.Query().Get("id"))
	route := strings.TrimSpace(r.URL.Query().Get("path"))

	if id == "" {
		writeError(w, http.StatusBadRequest, "el parámetro id es obligatorio")
		return
	}

	if route == "" {
		writeError(w, http.StatusBadRequest, "el parámetro path es obligatorio")
		return
	}

	mounted, ok := disk.GetMountedPartitionByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no existe una partición montada con el id: %s", id))
		return
	}

	file, err := os.Open(mounted.Path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("no se pudo abrir el disco: %v", err))
		return
	}
	defer file.Close()

	fileContent, err := filesystem.ReadFileForBrowser(file, mounted.Start, route)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := FSFileResponse{
		ID:        mounted.ID,
		DiskPath:  mounted.Path,
		Partition: mounted.Name,
		File:      fileContent,
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Archivo leído correctamente",
		Data:    response,
	})
}
