package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// Type definitions needed for the server (minimal versions)
type ServerWorkflowEvent interface{}

type ServerRecordedWorkflow struct {
	Name      string                `json:"name"`
	StartTime uint64                `json:"start_time"`
	EndTime   uint64                `json:"end_time"`
	Events    []ServerWorkflowEvent `json:"events"`
}

// Server configuration
type ServerConfig struct {
	Port                int    `json:"port"`
	Host                string `json:"host"`
	EnableCORS          bool   `json:"enable_cors"`
	LogRequests         bool   `json:"log_requests"`
	RecordingsDirectory string `json:"recordings_directory"`
}

// Recording session info
type RecordingSession struct {
	ID         string     `json:"id"`
	Status     string     `json:"status"` // "running", "stopped", "paused"
	StartTime  time.Time  `json:"start_time"`
	EndTime    *time.Time `json:"end_time,omitempty"`
	Duration   int64      `json:"duration_ms"`
	EventCount int        `json:"event_count"`
	Filename   string     `json:"filename"`
	Config     string     `json:"config"`
	ProcessID  int        `json:"process_id,omitempty"`
}

// Recording list response
type RecordingListResponse struct {
	Recordings []RecordingInfo `json:"recordings"`
	Total      int             `json:"total"`
}

// Individual recording info
type RecordingInfo struct {
	Filename   string     `json:"filename"`
	Size       int64      `json:"size_bytes"`
	ModTime    time.Time  `json:"modified_time"`
	EventCount int        `json:"event_count"`
	Duration   int64      `json:"duration_ms"`
	StartTime  *time.Time `json:"start_time,omitempty"`
	EndTime    *time.Time `json:"end_time,omitempty"`
}

// Start recording request
type StartRecordingRequest struct {
	NoScreenshot bool   `json:"no_screenshot"`
	NoMove       bool   `json:"no_move"`
	Config       string `json:"config,omitempty"`
}

// Global server state
var (
	currentSession *RecordingSession
	serverConfig   = ServerConfig{
		Port:                3000,
		Host:                "localhost",
		EnableCORS:          true,
		LogRequests:         true,
		RecordingsDirectory: ".",
	}
)

// Initialize Fiber server
func createServer() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "ClaraVerse Observer API",
		ServerHeader: "ClaraVerse-Observer",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
				"code":    code,
			})
		},
	})

	// Middleware
	if serverConfig.EnableCORS {
		app.Use(cors.New(cors.Config{
			AllowOrigins: "*",
			AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders: "Origin,Content-Type,Accept,Authorization",
		}))
	}

	if serverConfig.LogRequests {
		app.Use(logger.New())
	}

	// Routes
	setupRoutes(app)

	return app
}

// Setup API routes
func setupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Recording control endpoints
	api.Post("/recording/start", startRecording)
	api.Post("/recording/stop", stopRecording)
	api.Get("/recording/status", getRecordingStatus)
	api.Post("/recording/pause", pauseRecording)
	api.Post("/recording/resume", resumeRecording)

	// Recording management endpoints
	api.Get("/recordings", listRecordings)
	api.Get("/recordings/:filename", getRecording)
	api.Get("/recordings/:filename/download", downloadRecording)
	api.Delete("/recordings/:filename", deleteRecording)
	api.Get("/recordings/:filename/info", getRecordingInfo)

	// Server endpoints
	api.Get("/health", healthCheck)
	api.Get("/config", getServerConfig)
	api.Post("/config", updateServerConfig)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "ClaraVerse Observer API",
			"version": "1.0.0",
			"status":  "running",
			"endpoints": []string{
				"/api/v1/recording/start",
				"/api/v1/recording/stop",
				"/api/v1/recording/status",
				"/api/v1/recordings",
				"/api/v1/health",
			},
		})
	})
}

// Start recording endpoint
func startRecording(c *fiber.Ctx) error {
	if currentSession != nil && currentSession.Status == "running" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Recording is already running",
			"session": currentSession,
		})
	}

	var req StartRecordingRequest
	if err := c.BodyParser(&req); err != nil {
		// Default values if no body provided
		req = StartRecordingRequest{
			NoScreenshot: false,
			NoMove:       false,
		}
	}

	// Check if recorder.exe exists, if not build it
	recorderPath := filepath.Join(serverConfig.RecordingsDirectory, "ui_recorder.exe")
	if _, err := os.Stat(recorderPath); os.IsNotExist(err) {
		log.Println("Building ui_recorder.exe...")
		buildArgs := []string{"build", "-o", "ui_recorder.exe", "main_enhanced.go", "ui_automation.go", "accessibility_detector.go"}
		buildCmd := exec.Command("go", buildArgs...)
		buildCmd.Dir = serverConfig.RecordingsDirectory

		if err := buildCmd.Run(); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   true,
				"message": fmt.Sprintf("Failed to build recorder: %v", err),
			})
		}
		log.Println("ui_recorder.exe built successfully")
	}

	// Build command arguments for the recorder
	var args []string
	if req.NoScreenshot {
		args = append(args, "--no_screenshot")
	}
	if req.NoMove {
		args = append(args, "--no_move")
	}

	// Start the recording process
	cmd := exec.Command("./ui_recorder.exe", args...)
	cmd.Dir = serverConfig.RecordingsDirectory

	err := cmd.Start()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Failed to start recording: %v", err),
		})
	}

	// Create session
	sessionID := fmt.Sprintf("session_%d", time.Now().Unix())
	currentSession = &RecordingSession{
		ID:        sessionID,
		Status:    "running",
		StartTime: time.Now(),
		Config:    fmt.Sprintf("screenshot=%v,move=%v", !req.NoScreenshot, !req.NoMove),
		ProcessID: cmd.Process.Pid,
	}

	log.Printf("Recording started with PID %d", cmd.Process.Pid)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Recording started successfully",
		"session": currentSession,
	})
}

// Stop recording endpoint
func stopRecording(c *fiber.Ctx) error {
	if currentSession == nil || currentSession.Status != "running" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "No active recording session",
		})
	}

	log.Printf("Stopping recording session %s with PID %d", currentSession.ID, currentSession.ProcessID)

	// Create stop file for graceful shutdown
	stopFile := fmt.Sprintf("stop_%s.txt", currentSession.ID)
	if file, err := os.Create(stopFile); err == nil {
		file.WriteString("stop")
		file.Close()
		log.Printf("Created stop file: %s", stopFile)
	}

	// Give the process time to detect the stop file and save gracefully
	time.Sleep(2 * time.Second)

	// Windows-specific process termination as backup
	if currentSession.ProcessID > 0 {
		if runtime.GOOS == "windows" {
			// First check if process is still running
			checkCmd := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", currentSession.ProcessID))
			output, err := checkCmd.Output()
			if err != nil {
				log.Printf("Failed to check if process exists: %v", err)
			} else {
				outputStr := string(output)
				if !strings.Contains(outputStr, strconv.Itoa(currentSession.ProcessID)) {
					log.Printf("Process %d has already terminated gracefully", currentSession.ProcessID)
				} else {
					log.Printf("Process %d is still running, attempting graceful termination", currentSession.ProcessID)

					// Try graceful termination first
					cmd := exec.Command("taskkill", "/PID", strconv.Itoa(currentSession.ProcessID))
					err := cmd.Run()
					if err != nil {
						log.Printf("Graceful termination failed: %v, trying forceful termination", err)
						// Force kill if graceful fails
						forceCmd := exec.Command("taskkill", "/F", "/PID", strconv.Itoa(currentSession.ProcessID))
						forceErr := forceCmd.Run()
						if forceErr != nil {
							log.Printf("Failed to force terminate process: %v", forceErr)
						} else {
							log.Println("Successfully force terminated recorder process using taskkill /F")
						}
					} else {
						log.Println("Successfully terminated recorder process using taskkill")
					}
				}
			}
		} else {
			// Unix-like systems
			if process, err := os.FindProcess(currentSession.ProcessID); err == nil {
				// Send interrupt signal (equivalent to Ctrl+C)
				if err := process.Signal(os.Interrupt); err != nil {
					log.Printf("Failed to send interrupt signal, killing process: %v", err)
					process.Kill()
				} else {
					log.Println("Sent interrupt signal to recorder process")
				}
			}
		}

		// Wait longer for file to be written
		time.Sleep(5 * time.Second)
	}

	// Update session
	endTime := time.Now()
	currentSession.EndTime = &endTime
	currentSession.Status = "stopped"
	currentSession.Duration = endTime.Sub(currentSession.StartTime).Milliseconds()

	// Wait a bit more for file to be written
	time.Sleep(2 * time.Second)

	// Find the latest recording file
	files, _ := filepath.Glob(filepath.Join(serverConfig.RecordingsDirectory, "ui_recording_enhanced_*.json"))
	if len(files) > 0 {
		// Get the most recent file
		var latestFile string
		var latestTime time.Time
		for _, file := range files {
			if info, err := os.Stat(file); err == nil {
				if info.ModTime().After(latestTime) {
					latestTime = info.ModTime()
					latestFile = file
				}
			}
		}
		if latestFile != "" {
			currentSession.Filename = filepath.Base(latestFile)
			// Count events in the file
			if eventCount, err := countEventsInFile(latestFile); err == nil {
				currentSession.EventCount = eventCount
			}
			log.Printf("Recording saved to %s with %d events", currentSession.Filename, currentSession.EventCount)
		}
	} else {
		log.Println("No recording file found after stopping - checking again in 3 seconds...")
		time.Sleep(3 * time.Second)

		// Try again
		files, _ = filepath.Glob(filepath.Join(serverConfig.RecordingsDirectory, "ui_recording_enhanced_*.json"))
		if len(files) > 0 {
			var latestFile string
			var latestTime time.Time
			for _, file := range files {
				if info, err := os.Stat(file); err == nil {
					if info.ModTime().After(latestTime) {
						latestTime = info.ModTime()
						latestFile = file
					}
				}
			}
			if latestFile != "" {
				currentSession.Filename = filepath.Base(latestFile)
				if eventCount, err := countEventsInFile(latestFile); err == nil {
					currentSession.EventCount = eventCount
				}
				log.Printf("Recording found on second check: %s with %d events", currentSession.Filename, currentSession.EventCount)
			}
		} else {
			log.Println("Still no recording file found - process may have terminated unexpectedly")
		}
	}

	// Clean up stop file
	os.Remove(stopFile)

	response := fiber.Map{
		"success": true,
		"message": "Recording stopped successfully",
		"session": currentSession,
	}

	// Clear current session
	currentSession = nil

	return c.JSON(response)
}

// Get recording status endpoint
func getRecordingStatus(c *fiber.Ctx) error {
	if currentSession == nil {
		return c.JSON(fiber.Map{
			"recording": false,
			"session":   nil,
		})
	}

	// Update duration if still running
	if currentSession.Status == "running" {
		currentSession.Duration = time.Since(currentSession.StartTime).Milliseconds()
	}

	return c.JSON(fiber.Map{
		"recording": currentSession.Status == "running",
		"session":   currentSession,
	})
}

// Pause recording endpoint
func pauseRecording(c *fiber.Ctx) error {
	if currentSession == nil || currentSession.Status != "running" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "No active recording session to pause",
		})
	}

	// Note: This is a placeholder - actual pause functionality would require
	// modifying the main recording process to support pause/resume
	currentSession.Status = "paused"

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Recording paused (note: actual pause requires main process modification)",
		"session": currentSession,
	})
}

// Resume recording endpoint
func resumeRecording(c *fiber.Ctx) error {
	if currentSession == nil || currentSession.Status != "paused" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "No paused recording session to resume",
		})
	}

	currentSession.Status = "running"

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Recording resumed",
		"session": currentSession,
	})
}

// List recordings endpoint
func listRecordings(c *fiber.Ctx) error {
	files, err := filepath.Glob(filepath.Join(serverConfig.RecordingsDirectory, "ui_recording_enhanced_*.json"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Failed to list recordings: %v", err),
		})
	}

	var recordings []RecordingInfo
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		recordingInfo := RecordingInfo{
			Filename: filepath.Base(file),
			Size:     info.Size(),
			ModTime:  info.ModTime(),
		}

		// Try to get additional info from the file
		if eventCount, err := countEventsInFile(file); err == nil {
			recordingInfo.EventCount = eventCount
		}

		if startTime, endTime, duration, err := extractRecordingTimes(file); err == nil {
			recordingInfo.StartTime = startTime
			recordingInfo.EndTime = endTime
			recordingInfo.Duration = duration
		}

		recordings = append(recordings, recordingInfo)
	}

	return c.JSON(RecordingListResponse{
		Recordings: recordings,
		Total:      len(recordings),
	})
}

// Get specific recording endpoint
func getRecording(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Filename is required",
		})
	}

	filePath := filepath.Join(serverConfig.RecordingsDirectory, filename)
	if !strings.HasSuffix(filename, ".json") {
		filePath += ".json"
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error":   true,
			"message": "Recording not found",
		})
	}

	// Read and return the file content
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Failed to read recording: %v", err),
		})
	}

	// Try to parse as JSON to validate
	var jsonData interface{}
	if err := json.Unmarshal(content, &jsonData); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid JSON in recording file",
		})
	}

	c.Set("Content-Type", "application/json")
	return c.Send(content)
}

// Download recording endpoint
func downloadRecording(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Filename is required",
		})
	}

	filePath := filepath.Join(serverConfig.RecordingsDirectory, filename)
	if !strings.HasSuffix(filename, ".json") {
		filePath += ".json"
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error":   true,
			"message": "Recording not found",
		})
	}

	return c.Download(filePath)
}

// Delete recording endpoint
func deleteRecording(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Filename is required",
		})
	}

	filePath := filepath.Join(serverConfig.RecordingsDirectory, filename)
	if !strings.HasSuffix(filename, ".json") {
		filePath += ".json"
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error":   true,
			"message": "Recording not found",
		})
	}

	// Delete the file
	if err := os.Remove(filePath); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   true,
			"message": fmt.Sprintf("Failed to delete recording: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Recording deleted successfully",
	})
}

// Get recording info endpoint
func getRecordingInfo(c *fiber.Ctx) error {
	filename := c.Params("filename")
	if filename == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Filename is required",
		})
	}

	filePath := filepath.Join(serverConfig.RecordingsDirectory, filename)
	if !strings.HasSuffix(filename, ".json") {
		filePath += ".json"
	}

	// Check if file exists
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{
			"error":   true,
			"message": "Recording not found",
		})
	}

	recordingInfo := RecordingInfo{
		Filename: filepath.Base(filePath),
		Size:     info.Size(),
		ModTime:  info.ModTime(),
	}

	// Get additional info from the file
	if eventCount, err := countEventsInFile(filePath); err == nil {
		recordingInfo.EventCount = eventCount
	}

	if startTime, endTime, duration, err := extractRecordingTimes(filePath); err == nil {
		recordingInfo.StartTime = startTime
		recordingInfo.EndTime = endTime
		recordingInfo.Duration = duration
	}

	return c.JSON(recordingInfo)
}

// Health check endpoint
func healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "healthy",
		"timestamp": time.Now(),
		"uptime":    time.Since(time.Now()).String(),
	})
}

// Get server config endpoint
func getServerConfig(c *fiber.Ctx) error {
	return c.JSON(serverConfig)
}

// Update server config endpoint
func updateServerConfig(c *fiber.Ctx) error {
	var newConfig ServerConfig
	if err := c.BodyParser(&newConfig); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid configuration format",
		})
	}

	// Update only non-zero values
	if newConfig.Port > 0 {
		serverConfig.Port = newConfig.Port
	}
	if newConfig.Host != "" {
		serverConfig.Host = newConfig.Host
	}
	if newConfig.RecordingsDirectory != "" {
		serverConfig.RecordingsDirectory = newConfig.RecordingsDirectory
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Configuration updated",
		"config":  serverConfig,
	})
}

// Helper functions

// Count events in a recording file
func countEventsInFile(filePath string) (int, error) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return 0, err
	}

	var workflow ServerRecordedWorkflow
	if err := json.Unmarshal(content, &workflow); err != nil {
		return 0, err
	}

	return len(workflow.Events), nil
}

// Extract recording times from file
func extractRecordingTimes(filePath string) (*time.Time, *time.Time, int64, error) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, nil, 0, err
	}

	var workflow ServerRecordedWorkflow
	if err := json.Unmarshal(content, &workflow); err != nil {
		return nil, nil, 0, err
	}

	startTime := time.Unix(0, int64(workflow.StartTime)*int64(time.Millisecond))
	var endTime *time.Time
	var duration int64

	if workflow.EndTime > 0 {
		et := time.Unix(0, int64(workflow.EndTime)*int64(time.Millisecond))
		endTime = &et
		duration = int64(workflow.EndTime - workflow.StartTime)
	}

	return &startTime, endTime, duration, nil
}

// Main server function
func StartAPIServer() {
	app := createServer()

	log.Printf("🚀 ClaraVerse Observer API Server starting on %s:%d", serverConfig.Host, serverConfig.Port)
	log.Printf("📁 Recordings directory: %s", serverConfig.RecordingsDirectory)
	log.Printf("🌐 API endpoints available at: http://%s:%d/api/v1", serverConfig.Host, serverConfig.Port)

	address := fmt.Sprintf("%s:%d", serverConfig.Host, serverConfig.Port)
	log.Fatal(app.Listen(address))
}

// CLI entry point for server
func main() {
	if len(os.Args) > 1 && os.Args[1] == "server" {
		// Parse additional server arguments
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if strings.HasPrefix(arg, "--port=") {
				if port, err := strconv.Atoi(strings.TrimPrefix(arg, "--port=")); err == nil {
					serverConfig.Port = port
				}
			} else if strings.HasPrefix(arg, "--host=") {
				serverConfig.Host = strings.TrimPrefix(arg, "--host=")
			} else if strings.HasPrefix(arg, "--dir=") {
				serverConfig.RecordingsDirectory = strings.TrimPrefix(arg, "--dir=")
			}
		}
		StartAPIServer()
	} else {
		fmt.Println("Usage: go run api_server_clean.go server [--port=3000] [--host=localhost] [--dir=.]")
		fmt.Println("This starts the ClaraVerse Observer API server")
	}
}
