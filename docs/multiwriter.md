# How io.MultiWriter Works

## Overview

`io.MultiWriter` is a utility in Go's standard library that combines multiple `io.Writer` instances into a single `io.Writer`. When data is written, it is simultaneously written to all underlying writers.

## Usage in This Project

```go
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
```

## Data Flow

1. `io.Copy` reads a data chunk from the file (default 32KB buffer)
2. The chunk is written to `multiWriter`
3. `multiWriter` internally writes **the same chunk** to each hash instance sequentially
4. Repeat until the file is fully read

```
File → [32KB Buffer] → hash1.Write() (md5)
                     → hash2.Write() (sha1)
                     → hash3.Write() (sha256)
                     → hash4.Write() (sha512)
                     → hash5.Write() (crc64)
```

## FAQ

### Why is the file only read once?

`io.Copy` reads from the file only once, and `multiWriter` distributes the data to all hashes. This is much more efficient than reading the file separately for each algorithm.

### Is memory duplicated?

**No**. There is only one buffer in memory (approximately 32KB). Each hash's `Write()` method processes the data and updates its internal state, but **does not store the entire file content**. Hash algorithms are streaming and only maintain a fixed-size state.

## Summary

| Feature | Description |
|---------|-------------|
| File read count | 1 time |
| Memory usage | Constant (~32KB buffer + internal state per hash) |
| File content duplication | None |

