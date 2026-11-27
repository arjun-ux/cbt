package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	payload, _ := json.Marshal(map[string]string{
		"identifier": "superadmin",
		"password":   "Admin123!",
	})
	resp, err := http.Post("http://localhost:8081/api/v1/auth/login", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println("Login error:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var res map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&res)
	data, ok := res["data"].(map[string]interface{})
	if !ok {
		fmt.Println("No data in login response")
		os.Exit(1)
	}
	token := data["token"].(string)

	endpoints := []string{"/academic/classes", "/academic/subjects", "/academic/years"}
	for _, ep := range endpoints {
		req, _ := http.NewRequest("GET", "http://localhost:8081/api/v1"+ep, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("Endpoint %s error: %v\n", ep, err)
			continue
		}
		var rData map[string]interface{}
		json.NewDecoder(r.Body).Decode(&rData)
		r.Body.Close()
		fmt.Printf("Endpoint %s -> HTTP %d, Success: %v\n", ep, r.StatusCode, rData["success"])
	}
}
