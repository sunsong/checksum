package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"hash"
	"hash/crc64"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Supported algorithms
var supportedAlgorithms = []string{"md5", "sha1", "sha256", "sha512", "crc64"}

// FileChecksum represents the checksum results for a single file
type FileChecksum struct {
	Path      string            `json:"path"`
	Size      int64             `json:"size"`
	Checksums map[string]string `json:"checksums"`
	Error     string            `json:"error,omitempty"`
}

// Config holds the configuration for the checksum operation
type Config struct {
	Directory  string
	Algorithms []string
	Output     string // "json" or "csv"
	Recursive  bool
}

func main() {
	// Parse command-line flags
	dir := flag.String("dir", "", "Directory to scan")
	file := flag.String("file", "", "Single file to checksum")
	algos := flag.String("algo", "md5,sha1,sha256,sha512,crc64", "Comma-separated list of algorithms (md5,sha1,sha256,sha512,crc64)")
	output := flag.String("output", "json", "Output format: json or csv")
	recursive := flag.Bool("recursive", true, "Scan subdirectories recursively")
	flag.Parse()

	// Parse algorithms
	algorithms := parseAlgorithms(*algos)
	if len(algorithms) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no valid algorithms specified. Supported: %s\n", strings.Join(supportedAlgorithms, ", "))
		os.Exit(1)
	}

	config := Config{
		Directory:  *dir,
		Algorithms: algorithms,
		Output:     strings.ToLower(*output),
		Recursive:  *recursive,
	}

	// Validate output format
	if config.Output != "json" && config.Output != "csv" {
		fmt.Fprintf(os.Stderr, "Error: invalid output format '%s'. Use 'json' or 'csv'\n", config.Output)
		os.Exit(1)
	}

	// Determine the list of files to process
	var files []string
	var err error

	if *file != "" {
		// Single file mode
		info, err := os.Stat(*file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error accessing file: %v\n", err)
			os.Exit(1)
		}
		if info.IsDir() {
			fmt.Fprintf(os.Stderr, "Error: '%s' is a directory, use -dir flag instead\n", *file)
			os.Exit(1)
		}
		files = []string{*file}
	} else if *dir != "" {
		// Directory mode
		files, err = getFiles(config.Directory, config.Recursive)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Default to current directory
		files, err = getFiles(".", config.Recursive)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
			os.Exit(1)
		}
	}

	// Calculate checksums for all files
	results := make([]FileChecksum, 0, len(files))
	for _, file := range files {
		result := calculateChecksums(file, config.Algorithms)
		results = append(results, result)
	}

	// Output results
	switch config.Output {
	case "json":
		outputJSON(results)
	case "csv":
		outputCSV(results, config.Algorithms)
	}
}

// parseAlgorithms parses and validates the algorithm string
func parseAlgorithms(algos string) []string {
	parts := strings.Split(algos, ",")
	valid := make([]string, 0, len(parts))

	for _, algo := range parts {
		algo = strings.TrimSpace(strings.ToLower(algo))
		if isValidAlgorithm(algo) {
			valid = append(valid, algo)
		}
	}

	return valid
}

// isValidAlgorithm checks if the algorithm is supported
func isValidAlgorithm(algo string) bool {
	for _, supported := range supportedAlgorithms {
		if algo == supported {
			return true
		}
	}
	return false
}

// getFiles returns a list of files in the directory
func getFiles(dir string, recursive bool) ([]string, error) {
	var files []string

	if recursive {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, filepath.Join(dir, entry.Name()))
			}
		}
	}

	sort.Strings(files)
	return files, nil
}

// createHash creates a hash.Hash for the given algorithm
func createHash(algo string) hash.Hash {
	switch algo {
	case "md5":
		return md5.New()
	case "sha1":
		return sha1.New()
	case "sha256":
		return sha256.New()
	case "sha512":
		return sha512.New()
	case "crc64":
		return crc64.New(crc64.MakeTable(crc64.ECMA))
	default:
		return nil
	}
}

// calculateChecksums calculates all specified checksums for a file in a single read
func calculateChecksums(filePath string, algorithms []string) FileChecksum {
	result := FileChecksum{
		Path:      filePath,
		Checksums: make(map[string]string),
	}

	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer file.Close()

	// Get file info for size
	info, err := file.Stat()
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Size = info.Size()

	// Create hash instances for all algorithms
	hashes := make(map[string]hash.Hash)
	writers := make([]io.Writer, 0, len(algorithms))

	for _, algo := range algorithms {
		h := createHash(algo)
		if h != nil {
			hashes[algo] = h
			writers = append(writers, h)
		}
	}

	// Create a multi-writer to write to all hashes simultaneously
	multiWriter := io.MultiWriter(writers...)

	// Read the file once and write to all hashes
	_, err = io.Copy(multiWriter, file)
	if err != nil {
		result.Error = err.Error()
		return result
	}

	// Collect the checksums
	for algo, h := range hashes {
		result.Checksums[algo] = hex.EncodeToString(h.Sum(nil))
	}

	return result
}

// outputJSON outputs the results in JSON format
func outputJSON(results []FileChecksum) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
	}
}

// outputCSV outputs the results in CSV format
func outputCSV(results []FileChecksum, algorithms []string) {
	writer := csv.NewWriter(os.Stdout)
	defer writer.Flush()

	// Write header
	header := []string{"path", "size"}
	header = append(header, algorithms...)
	header = append(header, "error")
	writer.Write(header)

	// Write data rows
	for _, result := range results {
		row := []string{result.Path, fmt.Sprintf("%d", result.Size)}
		for _, algo := range algorithms {
			row = append(row, result.Checksums[algo])
		}
		row = append(row, result.Error)
		writer.Write(row)
	}
}
