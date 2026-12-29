package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	repair()

	if len(os.Args) == 2 && os.Args[1] == "dump" {
		dump()
		return
	}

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
