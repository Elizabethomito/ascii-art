ASCII Art Project
Overview

The ASCII Art Project is a Go-based command-line application that converts text into stylized ASCII art. It supports uppercase, lowercase, numbers, spaces, and common special characters. The project demonstrates working with string parsing, formatting, and terminal output in Go.

This project is designed as an educational tool for learning:

Go programming basics

Handling strings and characters

Generating terminal-based graphics using ASCII

Writing testable, modular code

Features

Converts any string input into ASCII art

Supports letters (A-Z, a-z), numbers (0-9), spaces, and common special characters

Handles multi-line input

Fully tested with a functional test suite

Minimal dependencies (only Go standard packages)

Installation

Clone the repository:

git clone https://github.com/your-username/asciiart.git
cd asciiart


Build the project:

go build -o ascii-art


This creates an executable ascii-art in the current directory.

Usage

Run the executable with a text string as an argument:

./ascii-art "Hello World"


For multi-line input, use escaped newlines:

./ascii-art "Hello\nWorld"

Example Outputs

Input: hello

 _              _   _          $
| |            | | | |         $
| |__     ___  | | | |   ___   $
|  _ \   / _ \ | | | |  / _ \  $
| | | | |  __/ | | | | | (_) | $
|_| |_|  \___| |_| |_|  \___/  $
                               $
                               $


Input: HELLO

 _    _   ______   _        _         ____   $
| |  | | |  ____| | |      | |       / __ \  $
| |__| | | |__    | |      | |      | |  | | $
|  __  | |  __|   | |      | |      | |  | | $
| |  | | | |____  | |____  | |____  | |__| | $
|_|  |_| |______| |______| |______|  \____/  $
                                             $
                                             $

Testing

A test script test.sh is included to verify project functionality:

./test.sh


This script will:

Check for Go version

Verify only standard packages are used

Run unit tests

Build the project

Execute functional tests with multiple input examples

Provide a summary of all test results

Project Structure
asciiart/
├── internal/
│   ├── parse/        # Parsing utilities
│   └── utils/        # Helper functions
├── utils/            # Optional utilities
├── ascii-art         # Compiled executable
├── go.mod
├── go.sum
└── test.sh           # Automated test suite

Contributing

Contributions are welcome! You can:

Add support for more symbols

Improve performance

Enhance the formatting options

Write additional test cases

License

This project is open-source and can be used freely. Add your preferred license here (e.g., MIT, Apache 2.0).

Learning Outcomes

By completing this project, you will:

Understand how to manipulate strings and characters in Go

Learn how to format multi-line ASCII output

Gain experience writing modular, testable Go code

Practice writing automated test scripts for CLI applications