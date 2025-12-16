package main

import (
	"fmt"
	"net/http"
	"io/ioutil"
	"encoding/json"
)

// APIResponse 定义API响应结构
type APIResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func main() {
	// 测试Hello World API
	resp, err := http.Get("http://localhost:8080/api/v1/hello")
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	var apiResp APIResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		fmt.Printf("Error unmarshaling response: %v\n", err)
		return
	}

	fmt.Printf("API Response: %+v\n", apiResp)
}