package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)

func main() {
	key := os.Args[2]
	command := os.Args[1]

	if command == "set" {
		value := os.Args[3]
	
		f, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

		if err != nil {
			fmt.Println(err)
			return
		}

		f.WriteString(key + "=" + value + "\n")
		f.Close()

	} else if command == "get" {
		found := false
	
		var result string
		f, err := os.Open("data.log")
	
		if err != nil {
			fmt.Println(err)
			return
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			k, v, _ := strings.Cut(scanner.Text(), "=")
			
			if k == key {
				result = v
				found = true
			}

		}

		f.Close()

		if found {
			fmt.Println(result)
		} else {
			fmt.Println("Result not found.")
		}

	}
}
