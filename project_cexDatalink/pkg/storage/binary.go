package storage

import (
	"cex-data-ingestor/pkg/types"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
)

// BinaryStorage manages append-only binary storage and index files for MarketData batches.
type BinaryStorage struct {
	DataFilePath  string
	IndexFilePath string
}

// NewBinaryStorage creates storage file paths and ensures the base directory exists.
func NewBinaryStorage(baseDir string) *BinaryStorage {
	_ = os.MkdirAll(baseDir, os.ModePerm)
	return &BinaryStorage{
		DataFilePath:  filepath.Join(baseDir, "market_data.bin"),
		IndexFilePath: filepath.Join(baseDir, "market_data.idx"),
	}
}

// FlushBatch appends a batch of MarketData records to the binary data file,
// writes a CRC checksum, and records the batch offset in the index file.
func (s *BinaryStorage) FlushBatch(batch []types.MarketData) (int64, error) {
	if len(batch) == 0 {
		return 0, nil
	}

	dataFile, err := os.OpenFile(s.DataFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return 0, err
	}
	defer dataFile.Close()

	// Capture the current file size to record the index offset.
	stat, err := dataFile.Stat()
	if err != nil {
		return 0, err
	}
	startOffset := stat.Size()

	// Allocate a single byte slice for the entire batch.
	binerBatch := make([]byte, len(batch)*56)
	for i, data := range batch {
		data.ToBinary(binerBatch[i*56 : (i+1)*56])
	}

	// Append a 4-byte CRC32 checksum at the end of the batch.
	checksum := crc32.ChecksumIEEE(binerBatch)
	checksumBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(checksumBytes, checksum)
	binerBatch = append(binerBatch, checksumBytes...)

	// Perform a single batched write to disk.
	_, err = dataFile.Write(binerBatch)
	if err != nil {
		return 0, err
	}

	if err = dataFile.Sync(); err != nil {
		return 0, err
	}

	// Record the index entry for the first record in the batch.
	err = s.writeIndex(batch[0].Timestamp, startOffset)
	if err != nil {
		return 0, err
	}

	return startOffset, nil
}

// writeIndex appends a timestamp-offset pair to the index file for fast batch lookup.
func (s *BinaryStorage) writeIndex(timestamp int64, offset int64) error {
	idxFile, err := os.OpenFile(s.IndexFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	defer idxFile.Close()

	buf := make([]byte, 16)
	binary.BigEndian.PutUint64(buf[0:8], uint64(timestamp))
	binary.BigEndian.PutUint64(buf[8:16], uint64(offset))

	_, err = idxFile.Write(buf)
	if err != nil {
		return err
	}
	return idxFile.Sync()
}
