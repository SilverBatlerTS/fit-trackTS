package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	token := flag.String("token", "", "JWT token for authentication")
	filePath := flag.String("file", "", "Path to FIT file to upload")
	sportType := flag.String("sport", "road_bike", "Sport type (road_bike, mtb, running)")
	name := flag.String("name", "Test Activity", "Activity name")
	apiURL := flag.String("api", "http://localhost:8080/api/v1/activities/upload", "API endpoint URL")

	flag.Parse()

	if *token == "" {
		fmt.Fprintf(os.Stderr, "Error: JWT token required. Use -token flag\n")
		os.Exit(1)
	}

	if *filePath == "" {
		fmt.Fprintf(os.Stderr, "Error: FIT file path required. Use -file flag\n")
		os.Exit(1)
	}

	// Verify file exists
	if _, err := os.Stat(*filePath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: File not found: %s\n", *filePath)
		os.Exit(1)
	}

	// Upload file
	if err := uploadActivity(*token, *filePath, *sportType, *name, *apiURL); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func uploadActivity(token, filePath, sportType, name, apiURL string) error {
	// Open file
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file field
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Add form fields
	if err := writer.WriteField("sport_type", sportType); err != nil {
		return fmt.Errorf("failed to write sport_type: %w", err)
	}

	if err := writer.WriteField("name", name); err != nil {
		return fmt.Errorf("failed to write name: %w", err)
	}

	// Close multipart writer
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", apiURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Print results
	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Response: %s\n", string(respBody))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("upload failed with status %d", resp.StatusCode)
	}

	return nil
}
