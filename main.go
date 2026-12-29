package main

import (
	"encoding/binary"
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

func writeEntry(kind byte, key string, value string) error {
	f, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return err
	}

	var buf []byte
	buf = append(buf, kind)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(key)))
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(value)))
	buf = append(buf, key...)

	buf = append(buf, value...)

	_, err = f.Write(buf)

	f.Close()

	return err
}

func readEntry(f *os.File) (byte, string, string, error) {
	header := make([]byte, 9)
	_, err := io.ReadFull(f, header)

	if err != nil {
		return 0, "", "", err
	}

	kind := header[0]
	keyLen := binary.BigEndian.Uint32(header[1:5])
	valueLen := binary.BigEndian.Uint32(header[5:9])

	keyBytes := make([]byte, keyLen)
	_, err = io.ReadFull(f, keyBytes)
	if err != nil {
		return 0, "", "", err
	}
	key := string(keyBytes)

	valueBytes := make([]byte, valueLen)
	_, err = io.ReadFull(f, valueBytes)
	if err != nil {
		return 0, "", "", err
	}
	value := string(valueBytes)

	return kind, key, value, nil
}

func repair() {
	f, err := os.Open("data.log")

	good := 0

	if err != nil {
		fmt.Println(err)
		return
	}

	defer f.Close()

	for {
		_, key, value, err := readEntry(f)

		if err == io.EOF {
			break
		}

		if err != nil {
			break
		} else {
			good = good + 9 + len(key) + len(value)
		}
	}

	fmt.Println(good)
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
