package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

type RegisterResp struct {
	AccessToken string `json:"access_token"`
}

func main() {
	// Register user first
	registerBody := map[string]string{
		"email":    fmt.Sprintf("testuser%d@test.com", time.Now().Unix()),
		"password": "TestPassword123",
		"username": fmt.Sprintf("testuser%d", time.Now().Unix()),
	}
	registerData, _ := json.Marshal(registerBody)

	registerResp, err := http.Post(
		"http://localhost:8080/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerData),
	)
	if err != nil {
		fmt.Printf("Error registering: %v\n", err)
		return
	}
	defer registerResp.Body.Close()

	if registerResp.StatusCode != 200 && registerResp.StatusCode != 201 {
		body, _ := io.ReadAll(registerResp.Body)
		fmt.Printf("Register failed (status %d): %s\n", registerResp.StatusCode, string(body))
		return
	}

	var regResp RegisterResp
	json.NewDecoder(registerResp.Body).Decode(&regResp)
	token := regResp.AccessToken

	if token == "" {
		fmt.Printf("No access token in response\n")
		return
	}

	fmt.Printf("Registration successful, token: %s\n", token)

	// Now upload FIT file
	filePath := "c:/Users/Silvart/Desktop/fit-track2/data/uploads/test_activity.fit"

	// Read file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create multipart writer
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file field
	part, err := writer.CreateFormFile("file", "test_activity.fit")
	if err != nil {
		fmt.Printf("Error creating form file: %v\n", err)
		return
	}

	_, err = io.Copy(part, file)
	if err != nil {
		fmt.Printf("Error copying file: %v\n", err)
		return
	}

	// Add form fields
	writer.WriteField("sport_type", "road_bike")
	writer.WriteField("name", "Test FIT Activity")
	writer.Close()

	// Create request
	req, err := http.NewRequest("POST", "http://localhost:8080/api/v1/activities/upload", body)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Print response
	fmt.Printf("Upload Status: %d\n", resp.StatusCode)
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("Upload Response: %s\n", string(respBody))
}
