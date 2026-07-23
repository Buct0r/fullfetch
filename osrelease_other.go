//go:build !linux

package main

func getOsReleaseID() string {
	return ""
}
