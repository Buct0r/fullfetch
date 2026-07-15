//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

func countWinget() int {
	count := 0
	paths := []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
	for _, path := range paths {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(0)
		k.Close()
		for _, name := range names {
			sub, err := registry.OpenKey(registry.LOCAL_MACHINE, path+`\`+name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			displayName, _, err := sub.GetStringValue("DisplayName")
			sub.Close()
			if displayName != "" {
				count++
			}
		}
	}
	return count
}

func countChoco() int {
	entries, err := os.ReadDir(os.Getenv("ProgramData") + "\\chocolatey\\lib\\")
	if err != nil {
		return 0
	}
	return len(entries)
}

func countScoop() int {
	entries, err := os.ReadDir(os.Getenv("USERPROFILE") + "\\scoop\\apps\\")
	if err != nil {
		return 0
	}
	return len(entries)
}
