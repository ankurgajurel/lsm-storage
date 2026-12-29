package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: set <key> <value> | get <key> | del <key>")
		return
	}

	key := os.Args[2]
	command := os.Args[1]

	if command == "set" {
		if len(os.Args) < 4 {
			fmt.Println("usage: set <key> <value> | get <key> | del <key>")
			return
		}

		value := os.Args[3]
	
		f, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

		if err != nil {
			fmt.Println(err)
			return
		}

		f.WriteString("set " + key + "=" + value + "\n")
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
			kind, rest, _ := strings.Cut(scanner.Text(), " ")
			k, v, _ := strings.Cut(rest, "=")
			
			if kind == "set" {
				if k == key {
					found = true
					result = v
				}
			} else if kind == "del" && k == key {
				found = false
			}
		}

		f.Close()

		if found {
			fmt.Println(result)
		} else {
			fmt.Println("Result not found.")
		}
	} else if command == "del" {
		f, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

		if err != nil {
			fmt.Println(err)
			return
		}

		f.WriteString("del " + key + "\n")

		f.Close()
	} else {
		fmt.Println("Unknown command: ", command)
	}
}
