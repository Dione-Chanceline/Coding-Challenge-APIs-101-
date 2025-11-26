package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var apiKey string
// PaymentRequest defines the request body for the API
type PaymentRequest struct {
	PhoneNumber string `json:"from"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
}

// PaymentResponse defines the API response structure
type PaymentResponse struct {
	TransactionID string `json:"reference"`
	Status        string `json:"status"`
	Message       string `json:"message"`
}

func main() {

	// Load API key
	loadApiKey()

	// Prompt user input and process payment
	promptInput("Enter payment details")

}

func loadApiKey() string{

	//  Load API key from .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env file:", err)
	}

	apiKey = os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API_KEY not set in .env")
	}

	return apiKey

}

func promptInput(_ string) string {
	//  Prompt user input
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter mobile money number: ")
	phone, _ := reader.ReadString('\n')
	phone = strings.TrimSpace(phone)

	fmt.Print("Enter amount: ")
	amount, _ := reader.ReadString('\n')
	amount = strings.TrimSpace(amount)

	fmt.Print("Enter description: ")
	description, _ := reader.ReadString('\n')
	description = strings.TrimSpace(description)

	// Build request body
	reqBody := PaymentRequest{
		PhoneNumber: phone,
		Amount:      amount,
		Description: description,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Fatal("Failed to encode JSON:", err)
	}

	// Send payment request
	sendPaymentRequest(jsonData, apiKey)
	
	return ""
}

func sendPaymentRequest(jsonData []byte, apiKey string) PaymentResponse {
	// Send payment request
	url := "https://demo.campay.net/api/collect/"
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		log.Fatal("Failed to create HTTP request:", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("HTTP request failed:", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("\nRaw API Response:")
	fmt.Println(string(body))

	var paymentResp PaymentResponse
	if err := json.Unmarshal(body, &paymentResp); err != nil {
		log.Fatal("Failed to parse JSON response:", err)
	}

	if paymentResp.TransactionID == "" {
		log.Fatal("No reference returned. Cannot check transaction status.")
	}

	//  Wait a bit for user to complete transaction
	fmt.Println("\nPlease complete the mobile money prompt on your phone...")
	time.Sleep(10 * time.Second) // wait 10s before polling

	//  Poll until transaction completes
	finalResp := waitForTransaction(paymentResp.TransactionID, apiKey)

	// Print final transaction status
	fmt.Println("\nFinal Transaction Status")
	fmt.Println("\n--------------------------------------------------------")
	fmt.Printf("Reference: %s\n", finalResp.TransactionID)
	fmt.Printf("Status: %s\n", finalResp.Status)
	fmt.Printf("Message: %s\n", finalResp.Message)
	fmt.Println("----------------------------------------------------------")

	return finalResp
}

// waitForTransaction polls the transaction status until it is SUCCESSFUL or has FAILED
func waitForTransaction(transactionID, apiKey string) PaymentResponse {
	client := &http.Client{}
	statusURL := fmt.Sprintf("https://demo.campay.net/api/transaction/%s/", transactionID)

	for {
		req, _ := http.NewRequest("GET", statusURL, nil)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Token "+apiKey)

		resp, err := client.Do(req)
		if err != nil {
			log.Fatal("Error fetching transaction status:", err)
		}

		body, _ := ioutil.ReadAll(resp.Body)
		resp.Body.Close()

		var statusResp PaymentResponse
		if err := json.Unmarshal(body, &statusResp); err != nil {
			log.Println("Received raw response:", string(body))
			log.Fatal("Failed to parse status response:", err)
		}

		// final transaction status
		if strings.ToUpper(statusResp.Status) == "SUCCESSFUL" || strings.ToUpper(statusResp.Status) == "FAILED" {
			return statusResp
		}

		fmt.Println("Transaction pending... checking again in 3 seconds")
		time.Sleep(3 * time.Second)
	}
}
