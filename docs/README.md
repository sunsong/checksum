# Checksum Tool

A command-line utility for calculating file checksums using multiple hash algorithms.

## Features

- Support for multiple hash algorithms: MD5, SHA1, SHA256, SHA512, CRC64
- Calculate multiple checksums in a single file read (efficient I/O)
- Process single files or entire directories
- Recursive directory scanning
- Output in JSON or CSV format

## Installation

```bash
go build -o checksum.exe
```

## Usage

```bash
checksum.exe [options]
```

### Options

| Flag | Default | Description |
|------|---------|-------------|
| `-file` | (none) | Single file to checksum |
| `-dir` | (current dir) | Directory to scan |
| `-algo` | `md5,sha1,sha256,sha512,crc64` | Comma-separated list of algorithms |
| `-output` | `json` | Output format: `json` or `csv` |
| `-recursive` | `true` | Scan subdirectories recursively |

### Supported Algorithms

- `md5` - MD5 (128-bit)
- `sha1` - SHA-1 (160-bit)
- `sha256` - SHA-256 (256-bit)
- `sha512` - SHA-512 (512-bit)
- `crc64` - CRC-64 (64-bit, ECMA polynomial)

## Examples

### Single File

```bash
# Checksum a single file with all algorithms
checksum.exe -file main.go

# Checksum with specific algorithms
checksum.exe -file main.go -algo md5,sha256
```

### Directory

```bash
# Scan current directory recursively
checksum.exe

# Scan a specific directory
checksum.exe -dir ./src

# Scan directory non-recursively
checksum.exe -dir ./src -recursive=false
```

### Output Formats

```bash
# JSON output (default)
checksum.exe -file main.go -output json

# CSV output
checksum.exe -dir . -output csv
```

## Output Examples

### JSON Output

```json
[
  {
    "path": "main.go",
    "size": 6563,
    "checksums": {
      "md5": "60223e5c8eb235114805d069a17e8144",
      "sha256": "46f2b33ff0638d4a701c3b7d8bc9530fd897dae58f7bc70d6b67141d203f516f"
    }
  }
]
```

### CSV Output

```csv
path,size,md5,sha256,error
main.go,6563,60223e5c8eb235114805d069a17e8144,46f2b33ff0638d4a701c3b7d8bc9530fd897dae58f7bc70d6b67141d203f516f,
```

## How It Works

The tool uses `io.MultiWriter` to calculate multiple checksums in a single file read operation. This is more efficient than reading the file multiple times for each algorithm. See [multiwriter.md](multiwriter.md) for technical details.

