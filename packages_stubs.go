//go:build !windows

package main

func countWinget() int { return 0 }
func countChoco() int  { return 0 }
func countScoop() int  { return 0 }
