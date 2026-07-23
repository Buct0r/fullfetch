//go:build linux

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getOsReleaseID() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		fmt.Println("error: failed to retrieve distro ID")
		return ""
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "ID=") {
			id := strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
			return strings.ToLower(id)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("error: failed to read /etc/os-release: %v\n", err)
	}
	return ""
}
