# docker-wsl-bridge

[![CI](https://github.com/p2well/docker-wsl-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/p2well/docker-wsl-bridge/actions/workflows/ci.yml)

🌉 A lightweight bridge between Windows and Docker running in WSL

This is a small shim that transparently forwards Docker CLI commands from Windows to a Docker daemon running inside WSL. It allows you to use the native docker command on Windows without Docker Desktop, while keeping the engine fully inside WSL.

## Features

- Transparent forwarding of Docker CLI commands from Windows to WSL
- **Automatic Windows path conversion** for volume mounts (`-v`, `--volume`, `--mount`) — converts `C:\Users\...` to `/mnt/c/Users/...` so bind mounts work seamlessly
- No need for Docker Desktop or additional configuration
- Forwards stdin, stdout, stderr, and exit codes properly
- Minimal overhead - just a simple pass-through wrapper

## Building

```bash
go build -o docker.exe ./cmd/docker
```

## Installation

1. Build the wrapper: `go build -o docker.exe ./cmd/docker`
2. Copy `docker.exe` to a directory on your PATH (e.g., `C:\Program Files\Docker\`)
3. Ensure Docker is installed and running in your WSL distribution
4. Run Docker commands from Windows as usual: `docker ps`, `docker run`, etc.

## Usage

Once installed, simply use Docker commands on Windows as you normally would:

```bash
docker ps
docker run -it ubuntu bash
docker compose up
```

All commands are transparently forwarded to the Docker daemon running in WSL.

### Windows Path Conversion

Volume mount paths are automatically converted from Windows to WSL format:

```bash
# You write (Windows paths):
docker run -v C:\Users\dev\project:/data myimage
docker run --mount type=bind,source=C:\Users\dev\project,target=/data myimage

# The bridge converts to (WSL paths):
wsl docker run -v /mnt/c/Users/dev/project:/data myimage
wsl docker run --mount type=bind,source=/mnt/c/Users/dev/project,target=/data myimage
```

Supported:
- Absolute Windows paths (`C:\...`, `D:/...`) in `-v`, `--volume`, and `--mount` flags
- Relative Windows paths (`.\path`, `..\path`) — resolved against the current working directory

Named volumes and Linux paths are passed through unchanged.

## Requirements

- Windows with WSL 2
- Docker installed in your WSL distribution
- Go 1.26+ (for building)
