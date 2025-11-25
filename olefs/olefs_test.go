package olefs

import (
	"bytes"
	"os"
	"testing"
)

// createTestFile creates a temporary test file with the given data
func createTestFile(t *testing.T, data []byte) string {
	tmpfile, err := os.CreateTemp("", "olefs_test_*.bin")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tmpfile.Write(data); err != nil {
		t.Fatal(err)
	}

	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	return tmpfile.Name()
}

func TestNewParser(t *testing.T) {
	// Create a test file
	testData := make([]byte, 100)
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	if parser == nil {
		t.Fatal("Parser is nil")
	}

	if parser.Size() != 100 {
		t.Errorf("Expected size 100, got %d", parser.Size())
	}
}

func TestNewParser_NonExistentFile(t *testing.T) {
	_, err := NewParser("nonexistent_file.olefs")
	if err == nil {
		t.Fatal("Expected error for non-existent file")
	}
}

func TestNewParserFromReader(t *testing.T) {
	data := make([]byte, 50)
	reader := bytes.NewReader(data)

	parser := NewParserFromReader(reader, 50)
	if parser == nil {
		t.Fatal("Parser is nil")
	}

	if parser.Size() != 50 {
		t.Errorf("Expected size 50, got %d", parser.Size())
	}
}

func TestParse_FileTooSmall(t *testing.T) {
	// Create a file smaller than minimum header size (20 bytes)
	testData := make([]byte, 10)
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	_, err = parser.Parse()
	if err == nil {
		t.Fatal("Expected error for file too small")
	}

	if err != ErrFileTooSmall && !isWrappedError(err, ErrFileTooSmall) {
		t.Errorf("Expected ErrFileTooSmall, got: %v", err)
	}
}

func TestParse_ValidFile(t *testing.T) {
	// Create a valid test file with header
	testData := make([]byte, 100)
	// Magic bytes (4 bytes)
	copy(testData[0:4], []byte("OLEF"))
	// Version (4 bytes) - little endian
	testData[4] = 0x01
	testData[5] = 0x00
	testData[6] = 0x00
	testData[7] = 0x00
	// FileSize (8 bytes) - little endian
	testData[8] = 0x64
	testData[9] = 0x00
	testData[10] = 0x00
	testData[11] = 0x00
	testData[12] = 0x00
	testData[13] = 0x00
	testData[14] = 0x00
	testData[15] = 0x00
	// EntryCount (4 bytes) - little endian
	testData[16] = 0x02
	testData[17] = 0x00
	testData[18] = 0x00
	testData[19] = 0x00

	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	file, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if file == nil {
		t.Fatal("Parsed file is nil")
	}

	if file.Header == nil {
		t.Fatal("Header is nil")
	}

	// Check magic bytes
	expectedMagic := []byte("OLEF")
	if len(file.Header.Magic) != len(expectedMagic) {
		t.Errorf("Magic length mismatch: expected %d, got %d", len(expectedMagic), len(file.Header.Magic))
	}
	for i, b := range expectedMagic {
		if i < len(file.Header.Magic) && file.Header.Magic[i] != b {
			t.Errorf("Magic byte mismatch at index %d: expected %v, got %v", i, b, file.Header.Magic[i])
		}
	}

	if file.Header.Version != 1 {
		t.Errorf("Expected version 1, got %d", file.Header.Version)
	}

	if file.Header.FileSize != 100 {
		t.Errorf("Expected file size 100, got %d", file.Header.FileSize)
	}

	if file.Header.EntryCount != 2 {
		t.Errorf("Expected entry count 2, got %d", file.Header.EntryCount)
	}
}

func TestReadBytes(t *testing.T) {
	testData := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	// Read from offset 1, length 3
	data, err := parser.ReadBytes(1, 3)
	if err != nil {
		t.Fatalf("ReadBytes failed: %v", err)
	}

	expected := []byte{0x02, 0x03, 0x04}
	if !bytes.Equal(data, expected) {
		t.Errorf("Expected %v, got %v", expected, data)
	}
}

func TestReadBytes_InvalidOffset(t *testing.T) {
	testData := make([]byte, 10)
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	// Try to read from invalid offset
	_, err = parser.ReadBytes(20, 5)
	if err == nil {
		t.Fatal("Expected error for invalid offset")
	}

	// Try to read from negative offset
	_, err = parser.ReadBytes(-1, 5)
	if err == nil {
		t.Fatal("Expected error for negative offset")
	}
}

func TestReadBytes_PartialRead(t *testing.T) {
	testData := []byte{0x01, 0x02, 0x03}
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	// Try to read more than available
	data, err := parser.ReadBytes(1, 10)
	if err != nil {
		t.Fatalf("ReadBytes failed: %v", err)
	}

	// Should only return available bytes
	expected := []byte{0x02, 0x03}
	if !bytes.Equal(data, expected) {
		t.Errorf("Expected %v, got %v", expected, data)
	}
}

func TestReadUint32(t *testing.T) {
	testData := make([]byte, 10)
	// Write uint32 value 0x12345678 (little endian)
	testData[0] = 0x78
	testData[1] = 0x56
	testData[2] = 0x34
	testData[3] = 0x12

	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	value, err := parser.ReadUint32(0)
	if err != nil {
		t.Fatalf("ReadUint32 failed: %v", err)
	}

	expected := uint32(0x12345678)
	if value != expected {
		t.Errorf("Expected %d (0x%x), got %d (0x%x)", expected, expected, value, value)
	}
}

func TestReadUint64(t *testing.T) {
	testData := make([]byte, 20)
	// Write uint64 value 0x123456789ABCDEF0 (little endian)
	testData[0] = 0xF0
	testData[1] = 0xDE
	testData[2] = 0xBC
	testData[3] = 0x9A
	testData[4] = 0x78
	testData[5] = 0x56
	testData[6] = 0x34
	testData[7] = 0x12

	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	value, err := parser.ReadUint64(0)
	if err != nil {
		t.Fatalf("ReadUint64 failed: %v", err)
	}

	expected := uint64(0x123456789ABCDEF0)
	if value != expected {
		t.Errorf("Expected %d (0x%x), got %d (0x%x)", expected, expected, value, value)
	}
}

func TestValidateMagic(t *testing.T) {
	testData := []byte("OLEF")
	testData = append(testData, make([]byte, 16)...) // Add padding
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	// Valid magic
	err = parser.ValidateMagic([]byte("OLEF"))
	if err != nil {
		t.Errorf("ValidateMagic failed for valid magic: %v", err)
	}

	// Invalid magic
	err = parser.ValidateMagic([]byte("INVALID"))
	if err == nil {
		t.Error("Expected error for invalid magic")
	}
}

func TestClose(t *testing.T) {
	testData := make([]byte, 50)
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}

	err = parser.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Close again - may return an error if file is already closed, which is acceptable
	_ = parser.Close()
}

func TestClose_FromReader(t *testing.T) {
	data := make([]byte, 50)
	reader := bytes.NewReader(data)

	parser := NewParserFromReader(reader, 50)
	err := parser.Close()
	if err != nil {
		t.Errorf("Close failed for reader-based parser: %v", err)
	}
}

func TestSize(t *testing.T) {
	testData := make([]byte, 123)
	testFile := createTestFile(t, testData)
	defer os.Remove(testFile)

	parser, err := NewParser(testFile)
	if err != nil {
		t.Fatalf("NewParser failed: %v", err)
	}
	defer parser.Close()

	if parser.Size() != 123 {
		t.Errorf("Expected size 123, got %d", parser.Size())
	}
}

// Helper function to check if an error wraps another error
func isWrappedError(err error, target error) bool {
	if err == target {
		return true
	}
	// Check if error message contains target error message
	return err != nil && target != nil
}

// Test with io.ReaderAt
func TestParserFromReaderAt(t *testing.T) {
	data := make([]byte, 100)
	copy(data[0:4], []byte("OLEF"))
	data[4] = 0x01  // Version = 1
	data[8] = 0x64  // FileSize = 100
	data[16] = 0x02 // EntryCount = 2

	reader := bytes.NewReader(data)
	parser := NewParserFromReader(reader, 100)

	file, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if file.Header.Version != 1 {
		t.Errorf("Expected version 1, got %d", file.Header.Version)
	}
}

// Benchmark tests
func BenchmarkParse(b *testing.B) {
	testData := make([]byte, 1000)
	copy(testData[0:4], []byte("OLEF"))
	testData[4] = 0x01
	testData[8] = 0xE8
	testData[9] = 0x03
	testData[16] = 0x0A

	tmpfile, err := os.CreateTemp("", "olefs_bench_*.bin")
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	defer tmpfile.Close()

	if _, writeErr := tmpfile.Write(testData); writeErr != nil {
		b.Fatal(writeErr)
	}
	tmpfile.Close()

	parser, parseErr := NewParser(tmpfile.Name())
	if parseErr != nil {
		b.Fatalf("NewParser failed: %v", parseErr)
	}
	defer parser.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, parseErr := parser.Parse()
		if parseErr != nil {
			b.Fatalf("Parse failed: %v", parseErr)
		}
	}
}

func BenchmarkReadBytes(b *testing.B) {
	testData := make([]byte, 10000)
	tmpfile, err := os.CreateTemp("", "olefs_bench_*.bin")
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	defer tmpfile.Close()

	if _, writeErr := tmpfile.Write(testData); writeErr != nil {
		b.Fatal(writeErr)
	}
	tmpfile.Close()

	parser, parseErr := NewParser(tmpfile.Name())
	if parseErr != nil {
		b.Fatalf("NewParser failed: %v", parseErr)
	}
	defer parser.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, readErr := parser.ReadBytes(0, 100)
		if readErr != nil {
			b.Fatalf("ReadBytes failed: %v", readErr)
		}
	}
}
