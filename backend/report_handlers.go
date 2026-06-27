package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"proyecto1/disk"
)

type ReportResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Path        string `json:"path"`
	URL         string `json:"url"`
	DotPath     string `json:"dotPath,omitempty"`
	DotURL      string `json:"dotUrl,omitempty"`
	DiskPath    string `json:"diskPath"`
	Partition   string `json:"partition"`
	Output      string `json:"output"`
	GeneratedAt string `json:"generatedAt"`
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	reportName := strings.TrimPrefix(r.URL.Path, "/api/reports/")
	reportName = strings.TrimSpace(strings.ToLower(reportName))

	if reportName == "" {
		writeError(w, http.StatusBadRequest, "debe indicar el nombre del reporte")
		return
	}

	reportName = normalizeReportNameAPI(reportName)

	if !isAllowedReportAPI(reportName) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("reporte no permitido: %s", reportName))
		return
	}

	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "el parámetro id es obligatorio")
		return
	}

	pathFileLS := strings.TrimSpace(r.URL.Query().Get("path_file_ls"))

	if (reportName == "file" || reportName == "ls") && pathFileLS == "" {
		writeError(w, http.StatusBadRequest, "el parámetro path_file_ls es obligatorio para el reporte "+reportName)
		return
	}

	mounted, ok := disk.GetMountedPartitionByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("no existe una partición montada con el id: %s", id))
		return
	}

	reportPath := buildReportOutputPathAPI(reportName, mounted.ID)
	command := buildReportCommandAPI(reportName, mounted.ID, reportPath, pathFileLS)

	commandMutex.Lock()
	output, err := executeCommandCaptureOutput(command, "")
	commandMutex.Unlock()

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if strings.Contains(output, "ERROR:") {
		writeError(w, http.StatusBadRequest, output)
		return
	}

	if _, err := os.Stat(reportPath); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("el reporte no fue generado correctamente: %v", err))
		return
	}

	responseType := reportTypeAPI(reportName)
	reportURL := buildFileURLAPI(reportPath)

	dotPath := ""
	dotURL := ""

	if responseType == "image" {
		dotCandidate := strings.TrimSuffix(reportPath, filepath.Ext(reportPath)) + ".dot"

		if _, err := os.Stat(dotCandidate); err == nil {
			dotPath = filepath.ToSlash(dotCandidate)
			dotURL = buildFileURLAPI(dotCandidate)
		}
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Reporte generado correctamente",
		Data: ReportResponse{
			ID:          mounted.ID,
			Name:        reportName,
			Type:        responseType,
			Path:        filepath.ToSlash(reportPath),
			URL:         reportURL,
			DotPath:     dotPath,
			DotURL:      dotURL,
			DiskPath:    mounted.Path,
			Partition:   mounted.Name,
			Output:      output,
			GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		},
	})
}

func handleStaticFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	requestedPath := strings.TrimPrefix(r.URL.Path, "/api/files/")
	requestedPath = strings.TrimSpace(requestedPath)

	if requestedPath == "" {
		writeError(w, http.StatusBadRequest, "ruta de archivo vacía")
		return
	}

	requestedPath = filepath.Clean(requestedPath)

	if strings.Contains(requestedPath, "..") {
		writeError(w, http.StatusBadRequest, "ruta inválida")
		return
	}

	if !strings.HasPrefix(filepath.ToSlash(requestedPath), "reportes/") {
		writeError(w, http.StatusForbidden, "solo se permite servir archivos de reportes")
		return
	}

	if _, err := os.Stat(requestedPath); err != nil {
		writeError(w, http.StatusNotFound, fmt.Sprintf("archivo no encontrado: %v", err))
		return
	}

	if strings.EqualFold(filepath.Ext(requestedPath), ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml")
	}

	http.ServeFile(w, r, requestedPath)
}

func normalizeReportNameAPI(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))

	switch name {
	case "bm_bloc":
		return "bm_block"
	case "arbol":
		return "tree"
	default:
		return name
	}
}

func isAllowedReportAPI(name string) bool {
	allowed := map[string]bool{
		"mbr":      true,
		"disk":     true,
		"sb":       true,
		"inode":    true,
		"block":    true,
		"bm_inode": true,
		"bm_block": true,
		"tree":     true,
		"file":     true,
		"ls":       true,
	}

	return allowed[name]
}

func buildReportOutputPathAPI(reportName string, id string) string {
	extension := reportExtensionAPI(reportName)
	safeID := sanitizeFileNameAPI(id)
	safeReportName := sanitizeFileNameAPI(reportName)

	fileName := fmt.Sprintf("%s_%s.%s", safeReportName, safeID, extension)

	return filepath.Join("reportes", "api", fileName)
}

func reportExtensionAPI(reportName string) string {
	switch reportName {
	case "bm_inode", "bm_block", "file":
		return "txt"
	default:
		return "svg"
	}
}

func reportTypeAPI(reportName string) string {
	switch reportName {
	case "bm_inode", "bm_block", "file":
		return "text"
	default:
		return "image"
	}
}

func buildReportCommandAPI(reportName string, id string, reportPath string, pathFileLS string) string {
	command := fmt.Sprintf(
		"rep -id=%s -path=%s -name=%s",
		quoteCommandValueAPI(id),
		quoteCommandValueAPI(reportPath),
		quoteCommandValueAPI(reportName),
	)

	if pathFileLS != "" {
		command += " -path_file_ls=" + quoteCommandValueAPI(pathFileLS)
	}

	return command
}

func buildFileURLAPI(localPath string) string {
	localPath = filepath.ToSlash(localPath)

	return "/api/files/" + localPath
}

func quoteCommandValueAPI(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, `"`, "")

	return `"` + value + `"`
}

func sanitizeFileNameAPI(value string) string {
	value = strings.TrimSpace(value)

	if value == "" {
		return "reporte"
	}

	var builder strings.Builder

	for _, r := range value {
		if r >= 'a' && r <= 'z' {
			builder.WriteRune(r)
			continue
		}

		if r >= 'A' && r <= 'Z' {
			builder.WriteRune(r)
			continue
		}

		if r >= '0' && r <= '9' {
			builder.WriteRune(r)
			continue
		}

		if r == '_' || r == '-' {
			builder.WriteRune(r)
			continue
		}

		builder.WriteRune('_')
	}

	return builder.String()
}
