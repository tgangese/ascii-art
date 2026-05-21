# ascii-art

This project recreates text using ASCII-art banners in Go.

The program reads banner files (`standard`, `shadow`, `thinkertoy`)
and renders user input as ASCII art in the terminal.


# Features

- Supports multiple banner styles
- Handles `\n` newlines
- Handles empty input
- Supports all printable ASCII characters
- Modular function architecture
- Includes unit tests


# Project Structure

```text
ascii-art/
├── main.go
├── banner.go
├── generate.go
├── render.go
├── split.go
├── validate.go
├── standard.txt
├── shadow.txt
├── thinkertoy.txt
└── README.md
```

# Function Responsibilities

 Function                Responsibility 

| `ValidateInput()`      Validates ASCII input 
| `LoadBanner()` |       Loads and parses banner files 
| `SplitInput()` |       Splits input using `\n` |
| `RenderLine()` |       Renders one line into ASCII rows 
| `GenerateArt()`|       Combines all rendered lines 
| `main()`       |       Controls program flow 


# Usage

## Standard banner

go run . "Hello"

## Shadow banner
go run . "Hello" shadow

## Thinkertoy banner

go run . "Hello" thinkertoy



# Examples

## Input

go run . "Hello\nThere"

## Output
```
 _    _          _   _
| |  | |        | | | |
| |__| |   ___  | | | |   ___
|  __  |  / _ \ | | | |  / _ \
| |  | | |  __/ | | | | | (_) |
|_|  |_|  \___| |_| |_|  \___/
```


## Author

group project