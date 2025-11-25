# olefs

A Go library for parsing olefs (OLE File System) files.

## Features

- Parse olefs file headers
- Read binary data from files with offset support
- Validate magic bytes
- Support for both file paths and io.ReaderAt interfaces
- Comprehensive error handling

## Installation

```bash
go get github.com/ElectricSaw/olefs
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/ElectricSaw/olefs/olefs"
)

func main() {
    // Create a new parser
    parser, err := olefs.NewParser("example.olefs")
    if err != nil {
        log.Fatal(err)
    }
    defer parser.Close()

    // Parse the file
    file, err := parser.Parse()
    if err != nil {
        log.Fatal(err)
    }

    // Access parsed data
    fmt.Printf("Version: %d\n", file.Header.Version)
    fmt.Printf("File Size: %d\n", file.Header.FileSize)
    fmt.Printf("Entry Count: %d\n", file.Header.EntryCount)
}
```

### Using with io.ReaderAt

```go
parser := olefs.NewParserFromReader(reader, fileSize)
file, err := parser.Parse()
```

### Reading Bytes

```go
// Read bytes from a specific offset
data, err := parser.ReadBytes(offset, length)

// Read uint32 value
value, err := parser.ReadUint32(offset)

// Read uint64 value
value, err := parser.ReadUint64(offset)
```

### Validating Magic Bytes

```go
err := parser.ValidateMagic([]byte("OLEF"))
if err != nil {
    log.Fatal("Invalid magic bytes")
}
```

## API Reference

### Types

- `Parser`: Main parser structure for olefs files
- `File`: Represents a parsed olefs file
- `Header`: Contains file header information (Magic, Version, FileSize, EntryCount)

### Functions

- `NewParser(filePath string) (*Parser, error)`: Creates a new parser from a file path
- `NewParserFromReader(reader io.ReaderAt, size int64) *Parser`: Creates a parser from an io.ReaderAt

### Methods

- `Parse() (*File, error)`: Parses the olefs file
- `ReadBytes(offset int64, length int) ([]byte, error)`: Reads bytes from a specific offset
- `ReadUint32(offset int64) (uint32, error)`: Reads a uint32 value
- `ReadUint64(offset int64) (uint64, error)`: Reads a uint64 value
- `ValidateMagic(expectedMagic []byte) error`: Validates magic bytes
- `Size() int64`: Returns the file size
- `Close() error`: Closes the underlying file

### Error Types

- `ErrInvalidFile`: Invalid olefs file
- `ErrFileTooSmall`: File is too small to be valid
- `ErrInvalidOffset`: Offset is out of bounds
- `ErrReadFailed`: Read operation failed
- `ErrInvalidMagic`: Invalid magic bytes

## Testing

Run tests with:

```bash
go test ./...
```

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

