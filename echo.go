package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func chaoticEcho(input string) string {
	rand.Seed(time.Now().UnixNano())
	emojis := []string{"🔥", "😂", "💀", "🌀", "🍌", "👻"}

	var result strings.Builder
	for _, ch := range input {
		r := rand.Float64()
		switch {
		case r < 0.1:
			result.WriteString(strings.ToUpper(string(ch)))
		case r < 0.2:
			result.WriteString(strings.ToLower(string(ch)))
		default:
			result.WriteRune(ch)
		}
	}

	out := result.String()

	// 30% chance to reverse text
	if rand.Float64() < 0.3 {
		runes := []rune(out)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		out = string(runes)
	}

	// 50% chance to append emoji
	if rand.Float64() < 0.5 {
		out += " " + emojis[rand.Intn(len(emojis))]
	}

	return out
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("🌀 Chaotic Echo (Go Edition)")
	fmt.Println("Type something and press Enter (type 'exit' to quit)")

	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "exit" {
			fmt.Println("Goodbye, chaos friend 👋")
			break
		}
		fmt.Println(chaoticEcho(text))
	}
}
