package main

import (
	"bufio"
	"fmt"
	"hash-identifier/hashid"
	"os"
	"strings"
)

func main() {
	printBanner()
	
	reader := bufio.NewReader(os.Stdin)
	
	for {
		fmt.Print("\n📝 Enter hash (or 'quit' to exit): ")
		
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			continue
		}
		
		input = strings.TrimSpace(input)
		
		if input == "quit" || input == "exit" || input == "q" {
			fmt.Println("👋 Goodbye!")
			break
		}
		
		if input != "" {
			analyzeHash(input)
		}
	}
}

func printBanner() {
	banner := `
╔══════════════════════════════════════════════╗
║          HASH IDENTIFIER v1.0               ║
║      Cyber Security Tool - Go Edition       ║
╚══════════════════════════════════════════════╝`
	fmt.Println(banner)
}

func analyzeHash(hash string) {
	fmt.Printf("\n🔍 Analyzing: %s\n", hash)
	fmt.Printf("📏 Length: %d characters\n", len(hash))
	
	matches := hashid.IdentifyHash(hash)
	
	if len(matches) == 0 {
		fmt.Println("❌ No matches found")
		showCharacteristics(hash)
		return
	}
	
	fmt.Printf("\n✅ Found %d possible match(es):\n\n", len(matches))
	
	for i, match := range matches {
		if i >= 10 {
			break
		}
		
		confidence := match.Confidence * 100
		indicator := "🟢"
		if confidence < 60 {
			indicator = "🟡"
		}
		if confidence < 40 {
			indicator = "🔴"
		}
		
		fmt.Printf("  %s %d. %-20s Confidence: %.0f%%\n", 
			indicator, i+1, match.HashType, confidence)
		fmt.Printf("     └─ %s\n", match.Description)
	}
}

func showCharacteristics(hash string) {
	fmt.Println("\n📊 Hash Characteristics:")
	fmt.Printf("  • Length: %d\n", len(hash))
	
	hasLower := strings.ContainsAny(hash, "abcdef")
	hasUpper := strings.ContainsAny(hash, "ABCDEF")
	hasDigit := strings.ContainsAny(hash, "0123456789")
	hasSpecial := strings.ContainsAny(hash, "$./*+=-_@#!%^&()")
	
	fmt.Println("  • Character types:")
	if hasLower { fmt.Println("    - Lowercase letters") }
	if hasUpper { fmt.Println("    - Uppercase letters") }
	if hasDigit { fmt.Println("    - Digits") }
	if hasSpecial { fmt.Println("    - Special characters") }
}