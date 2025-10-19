package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	server "second_homework/api"
	"time"
)

func getVersion(baseURL string) (string, error) {
	response, err := http.Get(baseURL + "/version")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func decodeString(baseURL, String string) (string, error) {
	request := server.DecodeRequest{
		InputString: String,
	}

	data, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(baseURL+"/decode", "application/json", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result server.DecodeResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", err
	}

	return result.OutputString, nil
}

func hardOperation(baseURL string, timeout time.Duration) (bool, int) {
	currentContext, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(currentContext, "GET", baseURL+"/hard-op", nil)
	if err != nil {
		return false, 0
	}

	client := &http.Client{}
	result, err := client.Do(request)

	if err != nil {
		return false, 0
	}
	defer result.Body.Close()

	return true, result.StatusCode
}

func main() {
	baseURL := "http://localhost:9090"

	version, err := getVersion(baseURL)
	if err != nil {
		log.Printf("Error getting version: %v", err)
	} else {
		fmt.Println(version)
	}

	result, err := decodeString(baseURL, "TVRTIEdvIGNvdXJzZQ==")
	if err != nil {
		log.Printf("Error decoding string: %v", err)
	} else {
		fmt.Println(result)
	}

	success, statusCode := hardOperation(baseURL, 15*time.Second)
	fmt.Printf("%t, %d\n", success, statusCode)
}
