package main

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// convertWindowsToWSLPath converts a Windows absolute path to a WSL mount path.
// Example: C:\Users\dev\project → /mnt/c/Users/dev/project
// Non-Windows paths are returned unchanged.
func convertWindowsToWSLPath(path string) string {
	if len(path) >= 3 && unicode.IsLetter(rune(path[0])) && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		drive := strings.ToLower(string(path[0]))
		rest := strings.ReplaceAll(path[2:], "\\", "/")
		return "/mnt/" + drive + rest
	}
	return path
}

// isWindowsAbsPath returns true if the path starts with a drive letter (e.g., C:\ or C:/).
func isWindowsAbsPath(path string) bool {
	return len(path) >= 3 && unicode.IsLetter(rune(path[0])) && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}

// isWindowsRelativePath returns true if the path uses Windows-style relative notation
// (starts with .\ or ..\ or ./ or ../) or contains backslashes.
func isWindowsRelativePath(path string) bool {
	if strings.HasPrefix(path, ".\\") || strings.HasPrefix(path, "..\\") ||
		strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") {
		return true
	}
	return false
}

// resolveAndConvertPath resolves a path (absolute or relative) to a WSL path.
// Absolute Windows paths are converted directly.
// Relative paths are resolved against the current working directory first.
func resolveAndConvertPath(path string) string {
	if isWindowsAbsPath(path) {
		return convertWindowsToWSLPath(path)
	}
	if isWindowsRelativePath(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return path
		}
		return convertWindowsToWSLPath(abs)
	}
	return path
}

// convertVolumeArg converts Windows paths in the value of a -v/--volume flag.
//
// Docker volume syntax: [host_path:]container_path[:options]
//
// The challenge on Windows is that drive letters contain a colon (C:\path),
// which collides with Docker's colon-delimited format. This function detects
// Windows drive-letter paths and skips that colon when splitting.
//
// Named volumes (e.g., "myvolume:/data") are left unchanged.
func convertVolumeArg(arg string) string {
	var hostPath, rest string

	if isWindowsAbsPath(arg) {
		// Host path starts with a drive letter (e.g., C:\path:/container:ro).
		// The drive-letter colon is at index 1; find the next colon after index 2.
		colonIdx := strings.Index(arg[2:], ":")
		if colonIdx >= 0 {
			colonIdx += 2
			hostPath = arg[:colonIdx]
			rest = arg[colonIdx:] // includes the leading colon
		} else {
			// No separator — entire arg is a host path
			return resolveAndConvertPath(arg)
		}
	} else if isWindowsRelativePath(arg) {
		// Relative path (e.g., .\out:/data or ./out:/data:ro)
		colonIdx := strings.Index(arg, ":")
		if colonIdx >= 0 {
			hostPath = arg[:colonIdx]
			rest = arg[colonIdx:]
		} else {
			return resolveAndConvertPath(arg)
		}
	} else {
		// Named volume or Linux path — no conversion needed
		return arg
	}

	return resolveAndConvertPath(hostPath) + rest
}

// convertMountArg converts Windows paths in the value of a --mount flag.
//
// Mount syntax: type=bind,source=C:\path,target=/container/path[,options...]
//
// Finds source= or src= keys and converts their values from Windows to WSL paths.
func convertMountArg(arg string) string {
	parts := strings.Split(arg, ",")
	for i, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			key := strings.ToLower(kv[0])
			if key == "source" || key == "src" {
				parts[i] = kv[0] + "=" + resolveAndConvertPath(kv[1])
			}
		}
	}
	return strings.Join(parts, ",")
}

// convertArgs walks the argument list and converts Windows paths in volume mount
// flags (-v, --volume, --mount) to WSL-compatible paths.
//
// Other arguments are passed through unchanged. This keeps the conversion scope
// narrow and predictable — see README for documented limitations.
func convertArgs(args []string) []string {
	// Short-circuit: skip conversion on non-Windows platforms
	if os.PathSeparator != '\\' {
		return args
	}

	result := make([]string, len(args))
	copy(result, args)

	for i := 0; i < len(result); i++ {
		arg := result[i]

		// -v <value> or --volume <value>
		if (arg == "-v" || arg == "--volume") && i+1 < len(result) {
			result[i+1] = convertVolumeArg(result[i+1])
			i++
			continue
		}

		// -v=<value>
		if strings.HasPrefix(arg, "-v=") {
			result[i] = "-v=" + convertVolumeArg(arg[3:])
			continue
		}

		// --volume=<value>
		if strings.HasPrefix(arg, "--volume=") {
			result[i] = "--volume=" + convertVolumeArg(arg[9:])
			continue
		}

		// --mount <value>
		if arg == "--mount" && i+1 < len(result) {
			result[i+1] = convertMountArg(result[i+1])
			i++
			continue
		}

		// --mount=<value>
		if strings.HasPrefix(arg, "--mount=") {
			result[i] = "--mount=" + convertMountArg(arg[8:])
			continue
		}
	}

	return result
}
