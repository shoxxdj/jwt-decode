package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

func decodeSegment(seg string) ([]byte, error) {
	// JWT utilise du base64 URL sans padding
	return base64.RawURLEncoding.DecodeString(seg)
}

func prettyPrintJSON(data []byte) {
	var out map[string]interface{}
	err := json.Unmarshal(data, &out)
	if err != nil {
		fmt.Println(string(data))
		return
	}

	pretty, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(pretty))

	// Affichage spécial des timestamps
	for k, v := range out {
		switch k {
		case "exp", "iat", "nbf":
			if ts, ok := v.(float64); ok {
				t := time.Unix(int64(ts), 0)
				fmt.Printf("→ %s (human): %s\n", k, t)
			}
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: jwtdecode <JWT_TOKEN>")
		os.Exit(1)
	}

	token := os.Args[1]
	parts := strings.Split(token, ".")

	if len(parts) != 3 {
		fmt.Println("Invalid JWT format")
		os.Exit(1)
	}

	header, err := decodeSegment(parts[0])
	if err != nil {
		fmt.Println("Header decode error:", err)
		os.Exit(1)
	}

	payload, err := decodeSegment(parts[1])
	if err != nil {
		fmt.Println("Payload decode error:", err)
		os.Exit(1)
	}

	signature, err := decodeSegment(parts[2])
	if err != nil {
		fmt.Println("Signature decode error:", err)
	}

	fmt.Println("===== HEADER =====")
	prettyPrintJSON(header)

	fmt.Println("\n===== PAYLOAD =====")
	prettyPrintJSON(payload)

	fmt.Println("\n===== SIGNATURE (base64url decoded) =====")
	fmt.Printf("%x\n", signature)
}
