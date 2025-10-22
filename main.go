package main

import "fmt"

func main() {
	cfg, err := LoadConfig("config.json")
	if err != nil {
		panic(err)
	}

	fmt.Printf("App Name: %s\n", cfg.AppName)
	fmt.Printf("Port: %d\n", cfg.Port)
	fmt.Printf("Debug: %v\n", cfg.Debug)

}
