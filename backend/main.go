package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"proyecto1/commands"
	"proyecto1/disk"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Output  string      `json:"output,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type ExecuteRequest struct {
	Command string `json:"command"`
	Input   string `json:"input,omitempty"`
}

type ExecuteResponse struct {
	Command string `json:"command"`
	Output  string `json:"output"`
}

type MountedPartitionDTO struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Fit    string `json:"fit"`
	Start  int32  `json:"start"`
	Size   int32  `json:"size"`
	Letter string `json:"letter"`
}

type SessionDTO struct {
	Active   bool   `json:"active"`
	ID       string `json:"id,omitempty"`
	Username string `json:"username,omitempty"`
	Group    string `json:"group,omitempty"`
	UID      int32  `json:"uid,omitempty"`
	GID      int32  `json:"gid,omitempty"`
	PartName string `json:"partitionName,omitempty"`
	DiskPath string `json:"diskPath,omitempty"`
}

var commandMutex sync.Mutex

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", withCORS(handleHealth))
	mux.HandleFunc("/api/execute", withCORS(handleExecute))
	mux.HandleFunc("/api/mounts", withCORS(handleMounts))
	mux.HandleFunc("/api/session", withCORS(handleSession))
	mux.HandleFunc("/api/fs/list", withCORS(handleFSList))
	mux.HandleFunc("/api/fs/file", withCORS(handleFSFile))
	mux.HandleFunc("/api/reports/", withCORS(handleReport))
	mux.HandleFunc("/api/files/", withCORS(handleStaticFile))

	port := getEnv("PORT", "8080")

	fmt.Println("Backend API REST iniciado")
	fmt.Println("URL local: http://localhost:" + port)
	fmt.Println("Endpoints disponibles:")
	fmt.Println("GET  /api/health")
	fmt.Println("POST /api/execute")
	fmt.Println("GET  /api/mounts")
	fmt.Println("GET  /api/session")
	fmt.Println("GET  /api/fs/list?id=551A&path=/")
	fmt.Println("GET  /api/fs/file?id=551A&path=/users.txt")
	fmt.Println("GET  /api/reports/tree?id=551A")
	fmt.Println("GET  /api/reports/inode?id=551A")
	fmt.Println("GET  /api/reports/block?id=551A")
	fmt.Println("GET  /api/reports/bm_inode?id=551A")
	fmt.Println("GET  /api/reports/bm_block?id=551A")
	fmt.Println("GET  /api/reports/disk?id=551A")
	fmt.Println("GET  /api/files/reportes/api/<archivo>")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Backend funcionando correctamente",
		Data: map[string]string{
			"service": "Proyecto MIA Fase 2 API",
			"time":    time.Now().Format("2006-01-02 15:04:05"),
		},
	})
}

func handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	var request ExecuteRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	request.Command = strings.TrimSpace(request.Command)

	if request.Command == "" {
		writeError(w, http.StatusBadRequest, "el campo command es obligatorio")
		return
	}

	commandMutex.Lock()
	defer commandMutex.Unlock()

	output, err := executeCommandCaptureOutput(request.Command, request.Input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Comando ejecutado",
		Output:  output,
		Data: ExecuteResponse{
			Command: request.Command,
			Output:  output,
		},
	})
}

func handleMounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	mountedPartitions := disk.GetMountedPartitions()

	result := make([]MountedPartitionDTO, 0, len(mountedPartitions))

	for _, mounted := range mountedPartitions {
		result = append(result, MountedPartitionDTO{
			ID:     mounted.ID,
			Path:   mounted.Path,
			Name:   mounted.Name,
			Type:   string(mounted.Type),
			Fit:    string(mounted.Fit),
			Start:  mounted.Start,
			Size:   mounted.Size,
			Letter: string(mounted.Letter),
		})
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Particiones montadas obtenidas correctamente",
		Data:    result,
	})
}

func handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		return
	}

	session, active := disk.GetCurrentSession()

	if !active {
		writeJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "No hay sesión activa",
			Data: SessionDTO{
				Active: false,
			},
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Sesión activa obtenida correctamente",
		Data: SessionDTO{
			Active:   true,
			ID:       session.ID,
			Username: session.Username,
			Group:    session.Group,
			UID:      session.UID,
			GID:      session.GID,
			PartName: session.Mounted.Name,
			DiskPath: session.Mounted.Path,
		},
	})
}

func executeCommandCaptureOutput(command string, input string) (string, error) {
	reader := bufio.NewReader(strings.NewReader(input))

	oldStdout := os.Stdout
	oldStderr := os.Stderr
	oldStdin := os.Stdin

	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		return "", fmt.Errorf("no se pudo capturar stdout: %w", err)
	}

	stderrReader, stderrWriter, err := os.Pipe()
	if err != nil {
		return "", fmt.Errorf("no se pudo capturar stderr: %w", err)
	}

	tempInput, err := createTempInputFile(input)
	if err != nil {
		return "", err
	}

	os.Stdout = stdoutWriter
	os.Stderr = stderrWriter

	if tempInput != nil {
		os.Stdin = tempInput
	}

	done := make(chan struct{})

	var stdoutOutput []byte
	var stderrOutput []byte

	go func() {
		stdoutOutput, _ = io.ReadAll(stdoutReader)
		done <- struct{}{}
	}()

	go func() {
		stderrOutput, _ = io.ReadAll(stderrReader)
		done <- struct{}{}
	}()

	commands.Execute(command, reader)

	stdoutWriter.Close()
	stderrWriter.Close()

	<-done
	<-done

	os.Stdout = oldStdout
	os.Stderr = oldStderr
	os.Stdin = oldStdin

	if tempInput != nil {
		name := tempInput.Name()
		tempInput.Close()
		os.Remove(name)
	}

	output := string(stdoutOutput)

	if len(stderrOutput) > 0 {
		output += "\n" + string(stderrOutput)
	}

	output = strings.TrimSpace(output)

	return output, nil
}

func createTempInputFile(input string) (*os.File, error) {
	tempFile, err := os.CreateTemp("", "mia-api-input-*.txt")
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear archivo temporal de entrada: %w", err)
	}

	if input != "" {
		if _, err := tempFile.WriteString(input); err != nil {
			tempFile.Close()
			os.Remove(tempFile.Name())
			return nil, fmt.Errorf("no se pudo escribir entrada temporal: %w", err)
		}
	}

	if _, err := tempFile.Seek(0, 0); err != nil {
		tempFile.Close()
		os.Remove(tempFile.Name())
		return nil, fmt.Errorf("no se pudo reiniciar entrada temporal: %w", err)
	}

	return tempFile, nil
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("error escribiendo JSON:", err)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, APIResponse{
		Success: false,
		Message: message,
	})
}

func getEnv(key string, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(key))

	if value == "" {
		return defaultValue
	}

	return value
}
