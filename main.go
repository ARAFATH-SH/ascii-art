package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"ascii-art/internal/ascii"
	"ascii-art/internal/image"
	"ascii-art/internal/output"
	"ascii-art/internal/server"
)

//go:embed all:web
var webFS embed.FS

const defaultWidth = 100

func main() {
	width := flag.Int("width", defaultWidth, "output width in characters")
	outputPath := flag.String("output", "", "output file path (.txt, .png, or .jpg)")
	input := flag.String("input", "", "ASCII text input file to convert into image")
	serve := flag.Bool("serve", false, "Start web UI server")
	portFlag := flag.Int("port", 0, "HTTP server port (default 8080, or $PORT)")

	flag.Usage = func() {
		fmt.Println("ASCII Art Generator & Web Server")
		fmt.Println("")
		fmt.Println("Usage:")
		fmt.Println("  Start Web UI:      go run . (or go run . --serve [--port 8080])")
		fmt.Println("  Image to ASCII:    go run . [options] <image-path>")
		fmt.Println("  ASCII to Image:    go run . --input <ascii-file> --output <image.png|image.jpg>")
		fmt.Println("")
		fmt.Println("Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Detect if web server should be launched
	envPort := os.Getenv("PORT")
	isCloudPortSet := envPort != ""
	noArgsProvided := flag.NArg() == 0 && *input == "" && *outputPath == ""

	if *serve || *portFlag > 0 || isCloudPortSet || noArgsProvided {
		port := 8080
		if *portFlag > 0 {
			port = *portFlag
		} else if isCloudPortSet {
			if p, err := strconv.Atoi(envPort); err == nil && p > 0 {
				port = p
			}
		}

		srv := server.New(server.Config{
			Port:       port,
			WebFS:      webFS,
			SamplePath: "testdata/sample.PNG",
		})

		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
		return
	}

	// Reverse workflow: ASCII text file to image
	if *input != "" {
		if *outputPath == "" {
			fmt.Println("Error: --output is required when using --input")
			return
		}
		data, err := os.ReadFile(*input)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if err := output.SaveASCIIAsImage(string(data), *outputPath); err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("ASCII image saved to %s\n", *outputPath)
		return
	}

	if flag.NArg() < 1 {
		flag.Usage()
		return
	}

	if *width <= 0 {
		fmt.Println("Error: width must be a positive integer")
		return
	}

	imagePath := flag.Arg(0)

	img, err := image.Load(imagePath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	targetWidth, targetHeight := image.CalculateDimensions(img, *width)
	resized := image.Resize(img, targetWidth, targetHeight)
	gray := image.GrayScale(resized)
	art := ascii.ConvertWithPatterns(gray)

	if *outputPath == "" {
		output.PrintASCII(art)
		return
	}

	if err := os.WriteFile(*outputPath, []byte(art), 0644); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("ASCII art saved to %s\n", *outputPath)
}
