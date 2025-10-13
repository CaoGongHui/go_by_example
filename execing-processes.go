package main

import (
	"os"
	"os/exec"
	"syscall"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	binary, lookErr := exec.LookPath("dir")
	if lookErr != nil {
		panic(lookErr)
	}

	args := []string{"ls", "-a", "-l"}

	env := os.Environ()
	execErr := syscall.Exec(binary, args, env)

	if execErr != nil {
		panic(execErr)
	}
}
