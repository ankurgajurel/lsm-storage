package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	repair()

	if len(os.Args) == 2 {
		arg := os.Args[1]
		if arg == "dump" {
			dump()
			return
		}
		if arg == "shell" {
			shell()
			return
		}
	}

	run(os.Args[1:])
}

func dump() {
	f, err := os.Open("data.log")

	if err != nil {
		fmt.Println(err)
		return
	}

	defer f.Close()
	for {
		kind, key, value, err := readEntry(f)

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(kind, key, value)
	}
}

func shell() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")

	for scanner.Scan() {
		line := scanner.Text()

		if line == "exit" || line == "return" {
			break
		} else {
			run(strings.SplitN(line, " ", 3))
		}

		fmt.Print("> ")

	}
}

func run(args []string) {
	if len(args) < 2 {
		fmt.Println("usage: set <key> <value> | get <key> | del <key>")
		return
	}

	key := args[1]
	command := args[0]

	if command == "set" {
		if len(args) < 3 {
			fmt.Println("usage: set <key> <value> | get <key> | del <key>")
			return
		}

		value := args[2]

		err := writeEntry(1, key, value)

		if err != nil {
			fmt.Println(err)
		}

	} else if command == "get" {
		found := false

		var result string
		f, err := os.Open("data.log")

		if err != nil {
			fmt.Println(err)
			return
		}

		for {
			kind, k, v, err := readEntry(f)

			if err == io.EOF {
				break
			}

			if err != nil {
				fmt.Println(err)
				return
			}

			if kind == 1 {
				if k == key {
					found = true
					result = v
				}
			} else if kind == 2 && k == key {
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
		err := writeEntry(2, key, "")

		if err != nil {
			fmt.Println(err)
		}

	} else {
		fmt.Println("Unknown command: ", command)
	}

}
