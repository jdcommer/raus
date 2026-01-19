package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jdcommer/raus/config"
	"github.com/jdcommer/raus/filter"
)

func main() {
	// 1. Parse Arguments
	configArg := flag.String("c", "", "Path to configuration file")
	outputArg := flag.String("o", "", "Path to output file")
	flag.Parse()

	// 2. Initialize Config Manager
	cfgManager := config.NewManager()

	// 3. Locate Config File
	configPath, err := cfgManager.LocateConfigFile(*configArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
	}

	// 4. Load & Watch Config
	if configPath != "" {
		err := cfgManager.Load(configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Fprintf(os.Stderr, "Using config: %s\n", configPath)

		// Start watching in background
		err = cfgManager.Watch(configPath, func(c config.Config) {
			fmt.Fprintf(os.Stderr, "Config reloaded. Excludes: %v\n", c.Excludes)
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not watch config file: %v\n", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "No configuration file found. Running without filtering.\n")
	}

	// 5. Setup Output
	var writer io.Writer = os.Stdout

	if *outputArg != "" {
		outFile, err := os.OpenFile(*outputArg, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening output file: %v\n", err)
			os.Exit(1)
		}
		defer outFile.Close()

		// Use MultiWriter to write to both stdout and file
		writer = io.MultiWriter(os.Stdout, outFile)
	}

	// 6. Run Filter
	f := filter.New(cfgManager)
	if err := f.Run(os.Stdin, writer); err != nil {
		fmt.Fprintf(os.Stderr, "Error processing logs: %v\n", err)
		os.Exit(1)
	}
}
