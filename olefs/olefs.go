package olefs

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// Error types
var (
	ErrInvalidFile   = errors.New("invalid olefs file")
	ErrFileTooSmall  = errors.New("file too small")
	ErrInvalidOffset = errors.New("invalid offset")
	ErrReadFailed    = errors.New("read failed")
	ErrInvalidMagic  = errors.New("invalid magic bytes")
)

// Parser represents an olefs file parser
type Parser struct {
	file   *os.File
	reader io.ReaderAt
	size   int64
}

// File represents a parsed olefs file structure
type File struct {
	Header *Header
	// Add more fields as needed for the specific olefs format
}

// Header represents the header of an olefs file
type Header struct {
	Magic      []byte
	Version    uint32
	FileSize   uint64
	EntryCount uint32
	// Add more header fields as needed
}

// NewParser creates a new parser for the given file path
func NewParser(filePath string) (*Parser, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	return &Parser{
		file:   file,
		reader: file,
		size:   stat.Size(),
	}, nil
}

// NewParserFromReader creates a new parser from an io.ReaderAt
func NewParserFromReader(reader io.ReaderAt, size int64) *Parser {
	return &Parser{
		file:   nil,
		reader: reader,
		size:   size,
	}
}

// Close closes the underlying file if it was opened by the parser
func (p *Parser) Close() error {
	if p.file != nil {
		return p.file.Close()
	}
	return nil
}

// Parse parses the olefs file and returns the parsed structure
func (p *Parser) Parse() (*File, error) {
	if p.size < 20 { // Minimum header size check (4 magic + 4 version + 8 size + 4 entry count)
		return nil, fmt.Errorf("%w: file size is %d bytes", ErrFileTooSmall, p.size)
	}

	header, err := p.parseHeader()
	if err != nil {
		return nil, fmt.Errorf("failed to parse header: %w", err)
	}

	// Validate magic bytes if needed (adjust magic bytes based on actual format)
	// if !bytes.Equal(header.Magic, []byte("OLEF")) {
	//     return nil, ErrInvalidMagic
	// }

	return &File{
		Header: header,
	}, nil
}

// parseHeader parses the header section of the olefs file
func (p *Parser) parseHeader() (*Header, error) {
	header := &Header{
		Magic: make([]byte, 4),
	}

	// Read magic bytes
	if _, err := p.reader.ReadAt(header.Magic, 0); err != nil {
		return nil, err
	}

	// Read version (assuming little-endian, adjust if needed)
	if err := binary.Read(io.NewSectionReader(p.reader, 4, 4), binary.LittleEndian, &header.Version); err != nil {
		return nil, err
	}

	// Read file size
	if err := binary.Read(io.NewSectionReader(p.reader, 8, 8), binary.LittleEndian, &header.FileSize); err != nil {
		return nil, err
	}

	// Read entry count
	if err := binary.Read(io.NewSectionReader(p.reader, 16, 4), binary.LittleEndian, &header.EntryCount); err != nil {
		return nil, err
	}

	return header, nil
}

// ReadBytes reads bytes from the specified offset
func (p *Parser) ReadBytes(offset int64, length int) ([]byte, error) {
	if offset < 0 || offset >= p.size {
		return nil, fmt.Errorf("%w: offset %d is out of bounds (file size: %d)", ErrInvalidOffset, offset, p.size)
	}

	if offset+int64(length) > p.size {
		length = int(p.size - offset)
	}

	buf := make([]byte, length)
	n, err := p.reader.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("%w: %v", ErrReadFailed, err)
	}

	return buf[:n], nil
}

// ReadUint32 reads a uint32 value from the specified offset
func (p *Parser) ReadUint32(offset int64) (uint32, error) {
	data, err := p.ReadBytes(offset, 4)
	if err != nil {
		return 0, err
	}
	if len(data) < 4 {
		return 0, ErrReadFailed
	}
	return binary.LittleEndian.Uint32(data), nil
}

// ReadUint64 reads a uint64 value from the specified offset
func (p *Parser) ReadUint64(offset int64) (uint64, error) {
	data, err := p.ReadBytes(offset, 8)
	if err != nil {
		return 0, err
	}
	if len(data) < 8 {
		return 0, ErrReadFailed
	}
	return binary.LittleEndian.Uint64(data), nil
}

// ValidateMagic validates the magic bytes at the beginning of the file
func (p *Parser) ValidateMagic(expectedMagic []byte) error {
	magic, err := p.ReadBytes(0, len(expectedMagic))
	if err != nil {
		return err
	}

	for i, b := range expectedMagic {
		if i >= len(magic) || magic[i] != b {
			return fmt.Errorf("%w: expected %v, got %v", ErrInvalidMagic, expectedMagic, magic)
		}
	}
	return nil
}

// Size returns the size of the file being parsed
func (p *Parser) Size() int64 {
	return p.size
}
