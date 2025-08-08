# Raeapteegi Lauamäng 🇪🇪

A Go implementation of the Estonian board game "Raeapteegi lauamäng", built to practice and demonstrate different levels of concurrency and networking in Go.

## Project Structure

This repository is structured into directories, where each directory represents a different implementation of the game with increasing technical complexity.

- **/single-process**: A complete, playable game that runs in a single console window. This version establishes the core game logic.
- **/tcp**: A client/server version of the game using raw TCP sockets for communication.

## Implementations

### Level 1: Single Process

This is the foundational implementation of the game. It runs as a single command-line application where players take turns entering their moves in the same terminal.

**Key Features:**
- Complete game logic, including player movement, dice rolling, and win conditions.
- A robust test suite to ensure the core rules are implemented correctly.
- A simple, text-based user interface for playing the game.

#### Running the Game

To run the single-process version of the game, use the following command:

```bash
go run ./single-process/main.go
```

#### Running Tests

To run the tests for all implementations, use the following command from the root directory:

```bash
go test -v ./...
```
