package main

import (
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Program: Merge 'Tegenrekeningnummer' and 'Tegenrekeninghouder' into 'Tegenrekening'
// - Input: CSV with ';' as delimiter
// - Output: Same CSV with merged column and filename with suffix '_samengevoegde_rekeninghouder'
// - CLI messages in Dutch

func main() {
	var (
		inputPath  string
		outputPath string
		delimiter  rune
	)

	flag.StringVar(&inputPath, "in", "", "Path to input CSV (required)")
	flag.StringVar(&outputPath, "out", "", "Path to output CSV (optional, default: same directory with '_samengevoegde_rekeninghouder' suffix)")
	flag.Func("delim", "Delimiter (default ';')", func(s string) error {
		if s == "" {
			delimiter = ';'
			return nil
		}
		r := []rune(s)
		if len(r) != 1 {
			return errors.New("delim moet één teken zijn") // Dutch: must be one character
		}
		delimiter = r[0]
		return nil
	})
	// Default delimiter is ';'
	delimiter = ';'
	flag.Parse()

	if inputPath == "" {
		fmt.Fprintln(os.Stderr, "Fout: geen invoerbestand opgegeven. Gebruik --in pad/naar/bestand.csv")
		os.Exit(2)
	}

	// Determine output path if not provided
	if outputPath == "" {
		outputPath = defaultMergedPath(inputPath)
	}

	if err := processFile(inputPath, outputPath, delimiter); err != nil {
		fmt.Fprintf(os.Stderr, "Fout tijdens verwerken: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Klaar. Bestand geschreven: %s\n", outputPath)
}

// defaultMergedPath returns the output path with '_samengevoegde_rekeninghouder' suffix before the extension.
func defaultMergedPath(in string) string {
	dir := filepath.Dir(in)
	base := filepath.Base(in)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	suffix := "_samengevoegde_rekeninghouder"
	if ext == "" {
		return filepath.Join(dir, name+suffix)
	}
	return filepath.Join(dir, name+suffix+ext)
}

// processFile reads the input CSV, merges columns, and writes the output CSV.
func processFile(inputPath, outputPath string, delim rune) error {
	in, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("kan invoerbestand niet openen: %w", err) // Dutch: cannot open input file
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("kan doelmap niet aanmaken: %w", err) // Dutch: cannot create output directory
	}
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("kan uitvoerbestand niet maken: %w", err) // Dutch: cannot create output file
	}
	defer func() {
		// Ensure writer is flushed before closing
		_ = out.Sync()
		_ = out.Close()
	}()

	reader := csv.NewReader(in)
	reader.Comma = delim
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1 // allow variable number of fields

	writer := csv.NewWriter(out)
	writer.Comma = delim
	defer writer.Flush()

	// Read header
	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("leeg bestand") // Dutch: empty file
		}
		return fmt.Errorf("kan kopregel niet lezen: %w", err) // Dutch: cannot read header
	}

	idxNummer := slices.IndexFunc(header, func(s string) bool {
		return strings.EqualFold(strings.TrimSpace(s), "Tegenrekeningnummer")
	})
	idxHouder := slices.IndexFunc(header, func(s string) bool {
		return strings.EqualFold(strings.TrimSpace(s), "Tegenrekeninghouder")
	})
	if idxNummer == -1 || idxHouder == -1 {
		return fmt.Errorf("vereiste kolommen niet gevonden: 'Tegenrekeningnummer' of 'Tegenrekeninghouder'") // Dutch: required columns not found
	}

	// Build new header: replace 'Tegenrekeningnummer' with 'Tegenrekening', skip 'Tegenrekeninghouder'
	outHeader := make([]string, 0, len(header)-1)
	for i, h := range header {
		switch i {
		case idxNummer:
			outHeader = append(outHeader, "Tegenrekening")
		case idxHouder:
			// skip
		default:
			outHeader = append(outHeader, h)
		}
	}
	if err := writer.Write(outHeader); err != nil {
		return fmt.Errorf("kan header niet schrijven: %w", err) // Dutch: cannot write header
	}

	// Process rows
	for {
		rec, err := reader.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("leesfout: %w", err) // Dutch: read error
		}

		nummer := strings.TrimSpace(rec[idxNummer])
		houder := strings.TrimSpace(rec[idxHouder])
		merged := strings.TrimSpace(nummer + " " + houder)

		outRec := make([]string, 0, len(outHeader))
		for i, v := range rec {
			switch i {
			case idxNummer:
				outRec = append(outRec, merged)
			case idxHouder:
				// skip
			default:
				outRec = append(outRec, v)
			}
		}
		// If record was shorter and we haven't filled all positions, pad with empty fields
		if len(outRec) < len(outHeader) {
			for len(outRec) < len(outHeader) {
				outRec = append(outRec, "")
			}
		}

		if err := writer.Write(outRec); err != nil {
			return fmt.Errorf("kan record niet schrijven: %w", err) // Dutch: cannot write record
		}
	}

	return nil
}
