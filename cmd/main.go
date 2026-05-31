package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/chicasso/livepreview/core/watcher"
	"github.com/chicasso/livepreview/utils"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		fmt.Println("Invalid usage: fspy <file_name / dir_name>")
		os.Exit(1)
	}
	fmt.Printf("File Name: %s\n", args[1])
	err := process(args[1])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func process(fileName string) error {
	file, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer file.Close()

	w, err := watcher.New(file)
	if err != nil {
		return fmt.Errorf("watcher: %w", err)
	}

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()

		err = w.Spy()
		if err != nil {
			fmt.Printf("Spy: %v\n", err.Error())
			os.Exit(1)
		}
	}()

	for range w.C {
		fmt.Printf("%s%sGetting diff...\n", utils.HardClear, utils.Reset)
		diff := w.GetColoredDiff()
		fmt.Println(diff)
	}

	wg.Wait()
	return nil
}
