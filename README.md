# ASCII Art Generator

A lightweight **Go-based ASCII Art Generator** that converts images into ASCII characters using grayscale processing and **3×3 pattern matching**.

The project also supports the reverse workflow: converting an existing ASCII art text file into a **PNG or JPEG image**.

---

<p align="center">
  <img src="art.jpg" alt="ASCII Art Example" width="700">
</p>

## Features

-  **Minimalist Web UI**: Clean white background with high-contrast black navigation bar
-  **Image to ASCII**: Drag-and-drop upload, adjustable width, 3×3 pattern matching, and density mapping
-  **Interactive Output Viewport**: Zoom in/out, light paper vs. dark terminal preview, copy to clipboard, and 1-click download as `.txt` or `.png`
-  **ASCII to Image (Reverse Workflow)**: Convert ASCII text back into PNG or JPEG images
-  **Self-Contained Go Server**: Embedded HTML/CSS/JS with zero external runtime dependencies
-  **Production Deployable**: Docker, Docker Compose, Render (`render.yaml`), Fly.io (`fly.toml`), and Cloud Run ready
-  **CLI & API Support**: Full backward compatibility with the CLI tool plus REST API endpoints


---


# How It Works

The main image-to-ASCII workflow is:

```text
                Input Image
                     │
                     ▼
              Load Image File
                     │
                     ▼
          Calculate Output Dimensions
                     │
                     ▼
              Resize Image
                     │
                     ▼
             Convert to Grayscale
                     │
                     ▼
        Divide Image into 3×3 Regions
                     │
                     ▼
        Extract Grayscale Pattern
                     │
                     ▼
       Compare with Character Patterns
                     │
                     ▼
          Find Best Matching Character
                     │
                     ▼
              Build ASCII Art
                     │
            ┌────────┴────────┐
            ▼                 ▼
        Terminal          Text File
```

---

# Image to ASCII

The first part of the application converts an image into ASCII characters.

## 1. Load the Image

The program receives an image path through the command line.

Supported image formats include:

- PNG
- JPEG/JPG

Example:

```bash
go run . testdata/sample.PNG
```

---

## 2. Calculate Output Dimensions

The output width can be specified using the `--width` option.

The program calculates the corresponding height based on the original image's aspect ratio.

Because terminal characters are generally taller than they are wide, an aspect-ratio correction is applied to make the generated ASCII art look more natural.

The default output width is:

```text
100
```

---

## 3. Resize the Image

Before converting the image, it is resized to the calculated dimensions.

This reduces the amount of data that needs to be processed and determines the approximate size of the final ASCII output.

---

## 4. Convert to Grayscale

The resized image is converted into grayscale.

Pixel brightness is represented approximately as:

```text
0   → Black
255 → White
```

The grayscale values are then used by the ASCII conversion algorithm.

---

# 3×3 Pattern Matching

The main feature of this project is its **3×3 pattern-matching algorithm**.

Instead of simply converting every individual pixel into a character, the program processes the image in **3×3 pixel regions**.

```text
┌───────────┐
│ x x x     │
│ x x x     │
│ x x x     │
└───────────┘
```

Each 3×3 region is converted into a normalized grayscale pattern.

The program then compares this pattern with predefined patterns representing ASCII characters.

---

## Character Patterns

The project contains predefined patterns for characters such as:

```text
(space)
.
:
-
|
/
\
+
#
@
```

## Pattern Matching Algorithm

For each 3×3 region:

1. Extract the grayscale values.
2. Normalize the values.
3. Compare the region with every predefined character pattern.
4. Calculate the difference between the patterns.
5. Select the character with the smallest difference.
6. Add that character to the generated ASCII output.

---

#  Installation

## Prerequisites

Make sure Go is installed on your system.

Check your Go installation:

```bash
go version
```

Clone the repository:

```bash
git clone <repository-url>
```

Navigate into the project:

```bash
cd ascii-art
```

Download the dependencies:

```bash
go mod download
```

---

#  Usage

## Convert an Image to ASCII

Run:

```bash
go run . <image-path>
```

Example:

```bash
go run . testdata/sample.PNG
```

The generated ASCII art will be displayed in the terminal.

---

## Specify Output Width

You can control the output width using `--width`.

```bash
go run . --width 150 testdata/sample.PNG
```

The default width is:

```text
100
```

A larger width generally produces more detailed ASCII art.

A smaller width produces a more compact result.

---

# Save ASCII Art to a Text File

Use the `--output` option:

```bash
go run . --width 150 --output art.txt testdata/sample.PNG
```

The generated ASCII art will be saved to:

```text
art.txt
```

The workflow becomes:

```text
sample.PNG
    │
    ▼
ASCII Conversion
    │
    ▼
art.txt
```

---

# ASCII Text to Image

An existing ASCII text file can be rendered into an image.

Use:

```bash
go run . --input art.txt --output art.jpg
```

You can also generate a PNG:

```bash
go run . --input art.txt --output art.png
```

Supported output formats:

```text
.png
.jpg
.jpeg
```

---

## ASCII to Image Workflow

```text
             ASCII Text File
                    │
                    ▼
             Read ASCII Data
                    │
                    ▼
          Calculate Image Size
                    │
                    ▼
          Render ASCII Characters
                    │
                    ▼
             Encode as Image
                    │
              ┌─────┴─────┐
              ▼           ▼
             PNG         JPEG
```

The generated image uses a fixed font and renders the ASCII characters onto an image background.

---

# Command-Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `--serve` | Start the Web UI HTTP server | `false` |
| `--port` | HTTP server port | `8080` (or `$PORT`) |
| `--width` | Width used when processing an image | `100` |
| `--output` | Output file path | Terminal |
| `--input` | ASCII text file used to generate an image | Not set |

---

# Running the Web UI

Simply run the application without arguments (or with `--serve`):

```bash
# Start Web UI on http://localhost:8080
go run .

# Or specify a custom port
go run . --port 3000
```

Open your browser and navigate to `http://localhost:8080`.

---

# Deployment Guide

The application compiles into a single static binary and includes production container configurations.

### 1. Deploy with Docker

Build and run the container locally or on any server with Docker:

```bash
# Build the production Docker image
docker build -t ascii-art-generator .

# Run the container on port 8080
docker run -d -p 8080:8080 --name ascii-art ascii-art-generator
```

Access the UI at `http://localhost:8080`.

### 2. Deploy with Docker Compose

A pre-configured `docker-compose.yml` is included:

```bash
docker compose up -d
```

### 3. Deploy to Render (Free Web Service)

1. Push this repository to GitHub or GitLab.
2. Go to [Render.com](https://render.com) and click **New + > Web Service**.
3. Select your repository.
4. Render will automatically detect `render.yaml` or Dockerfile.
5. Click **Create Web Service**. Your app is live with automatic SSL!

### 4. Deploy to Fly.io

Using the included `fly.toml`:

```bash
# Install flyctl if not already installed
curl -L https://fly.io/install.sh | sh

# Launch & deploy
fly launch
fly deploy
```

### 5. Deploy to Google Cloud Run

```bash
# Build & deploy container in one command
gcloud run deploy ascii-art \
  --source . \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

### 6. Deploy to Linux VPS (systemd service)

Compile the binary:

```bash
go build -ldflags="-s -w" -o /usr/local/bin/ascii-art .
```

Create `/etc/systemd/system/ascii-art.service`:

```ini
[Unit]
Description=ASCII Art Web Service
After=network.target

[Service]
Type=simple
User=www-data
Environment="PORT=8080"
ExecStart=/usr/local/bin/ascii-art
Restart=always

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ascii-art
```


---

# Contributing

Contributions are welcome.

Fork the repository:

```bash
git clone <your-repository-url>
cd ascii-art
```

Create a new branch:

```bash
git checkout -b feature/your-feature
```

Make your changes and commit them:

```bash
git add .
git commit -m "Add your feature"
```

Push your branch:

```bash
git push origin feature/your-feature
```

Then create a Pull Request.

