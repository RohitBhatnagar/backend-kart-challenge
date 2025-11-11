package coupon

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/bits-and-blooms/bloom/v3"
)

type CouponValidator interface {
	ValidateCoupon(code string) (bool, error)
}

type BloomCouponValidator struct {
	filters []*bloom.BloomFilter
}

func NewBloomCouponValidator(files []string) (CouponValidator, error) {
	filters := make([]*bloom.BloomFilter, len(files))
	for i, path := range files {
		filter := bloom.NewWithEstimates(10_000_000, 0.001)
		if err := loadFileToBloomFilter(path, filter); err != nil {
			fmt.Println("Error due to : ", err)
			return nil, errors.New("failed to load bloom filter from file: " + path)
		}
		filters[i] = filter
	}

	return &BloomCouponValidator{filters: filters}, nil
}

func (b *BloomCouponValidator) ValidateCoupon(code string) (bool, error) {
	cnt := 0
	for _, f := range b.filters {
		if f.TestString(code) {
			cnt++
		}
		if cnt >= 2 {
			return true, nil
		}
	}

	return false, nil
}

func loadFileToBloomFilter(path string, filter *bloom.BloomFilter) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open gz file %s: %w", path, err)
	}
	defer file.Close()

	// Create gzip reader to decompress on-the-fly
	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader for %s: %w", path, err)
	}
	defer gzReader.Close()

	scanner := bufio.NewScanner(gzReader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // skip empty lines
		}
		filter.AddString(line)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading gz file %s: %w", path, err)
	}

	fmt.Printf("Loaded coupons from %s successfully\n", path)
	return nil
}
