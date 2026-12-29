package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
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

		f, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

		if err != nil {
			fmt.Println(err)
			return
		}

		var buf []byte
		buf = append(buf, 1)
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(key)))
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(value)))
		buf = append(buf, key...)
		buf = append(buf, value...)
		f.Write(buf)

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

func dump() {
	f, err := os.Open("data.log")

	if err != nil {
		fmt.Println(err)
		return
	}

	defer f.Close()
	for {
		header := make([]byte, 9)
		_, err := io.ReadFull(f, header)

		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}

		kind := header[0]
		keyLen := binary.BigEndian.Uint32(header[1:5])
		valueLen := binary.BigEndian.Uint32(header[5:9])

		keyBytes := make([]byte, keyLen)
		io.ReadFull(f, keyBytes)
		key := string(keyBytes)

		valueBytes := make([]byte, valueLen)
		io.ReadFull(f, valueBytes)
		value := string(valueBytes)

		fmt.Println(kind, keyLen, valueLen, key, value)
	}
}
