# Linux Checksum Tools Comparison

## Built-in Tools

Linux systems come with several checksum command-line tools:

| Command | Algorithm |
|---------|-----------|
| `md5sum` | MD5 |
| `sha1sum` | SHA-1 |
| `sha256sum` | SHA-256 |
| `sha512sum` | SHA-512 |
| `cksum` | CRC |
| `b2sum` | BLAKE2 |

## Usage Examples

```bash
# Single file
md5sum file.txt
sha256sum file.txt

# Multiple files
sha256sum *.go

# Recursive directory
find . -type f -exec sha256sum {} \;

# Calculate multiple algorithms (requires multiple file reads)
md5sum file.txt && sha256sum file.txt
```

## Tool Comparison

| Feature | Linux Built-in Tools | This Project |
|---------|---------------------|--------------|
| Multi-algorithm calculation | ❌ Requires separate execution | ✅ Single read |
| JSON/CSV output | ❌ Plain text only | ✅ Supported |
| Single file read | ❌ Once per algorithm | ✅ Only once |
| Recursive scanning | Requires `find` | ✅ Built-in |

## Similar Third-Party Tools

### hashdeep

Supports multiple algorithms and recursive scanning.

```bash
# Install
sudo apt install hashdeep

# Usage example
hashdeep -r .
```

### rhash

Supports multiple algorithms and output formats, most similar to this project.

```bash
# Install
sudo apt install rhash

# Usage examples
rhash --md5 --sha256 -r .
rhash --json file.txt
```

## Summary

Advantages of this project's tool:

1. **Single read** - Uses `io.MultiWriter` to calculate all algorithms with one file read
2. **Structured output** - Native support for JSON and CSV formats, easy for programmatic parsing
3. **Simple commands** - No need to combine multiple commands or use `find`
4. **Cross-platform** - Go compiles to binaries that run on Windows, Linux, and macOS

