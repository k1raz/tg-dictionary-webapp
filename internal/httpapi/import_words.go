package httpapi

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

type importWordRecord struct {
	Word        string `json:"word"`
	Text        string `json:"text"`
	Translation string `json:"translation"`
	Explanation string `json:"explanation"`
	Example     string `json:"example"`
	UserNote    string `json:"user_note"`
	Note        string `json:"note"`
	Level       string `json:"level"`
	Topic       string `json:"topic"`
}

func ParseWordImport(reader io.Reader, filename, defaultTopic string) ([]addWordRequest, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read import file: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("import file is empty")
	}

	if strings.EqualFold(filepath.Ext(filename), ".json") {
		records, err := parseJSONWordImport(data, defaultTopic)
		if err != nil {
			return nil, err
		}
		return records, nil
	}

	records, err := parseDelimitedWordImport(data, defaultTopic)
	if err != nil {
		return nil, err
	}
	return records, nil
}

func parseJSONWordImport(data []byte, defaultTopic string) ([]addWordRequest, error) {
	var array []importWordRecord
	if err := json.Unmarshal(data, &array); err == nil {
		return requireImportRecords(normalizeImportRecords(array, defaultTopic))
	}

	var wrapper struct {
		Words []importWordRecord `json:"words"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("invalid json import format")
	}
	return requireImportRecords(normalizeImportRecords(wrapper.Words, defaultTopic))
}

func requireImportRecords(records []addWordRequest) ([]addWordRequest, error) {
	if len(records) == 0 {
		return nil, fmt.Errorf("import file contains no words")
	}
	return records, nil
}

func parseDelimitedWordImport(data []byte, defaultTopic string) ([]addWordRequest, error) {
	lines := strings.Split(string(data), "\n")
	records := make([]addWordRequest, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields, err := splitImportLine(line)
		if err != nil {
			return nil, err
		}
		record := recordFromFields(fields, defaultTopic)
		if strings.TrimSpace(record.Word) != "" {
			records = append(records, record)
		}
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("import file contains no words")
	}
	return records, nil
}

func splitImportLine(line string) ([]string, error) {
	if strings.Contains(line, "|") {
		return splitAndTrim(line, "|"), nil
	}

	reader := csv.NewReader(strings.NewReader(line))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	fields, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("invalid csv import line: %w", err)
	}
	for idx := range fields {
		fields[idx] = strings.TrimSpace(fields[idx])
	}
	return fields, nil
}

func splitAndTrim(value, sep string) []string {
	parts := strings.Split(value, sep)
	for idx := range parts {
		parts[idx] = strings.TrimSpace(parts[idx])
	}
	return parts
}

func recordFromFields(fields []string, defaultTopic string) addWordRequest {
	record := addWordRequest{Topic: strings.TrimSpace(defaultTopic)}
	if len(fields) > 0 {
		record.Word = fields[0]
	}
	if len(fields) > 1 {
		record.Translation = fields[1]
	}
	if len(fields) > 2 {
		record.Explanation = fields[2]
	}
	if len(fields) > 3 {
		record.Example = fields[3]
	}
	if len(fields) > 4 {
		record.UserNote = fields[4]
	}
	if len(fields) > 5 {
		record.Level = fields[5]
	}
	if len(fields) > 6 && strings.TrimSpace(fields[6]) != "" {
		record.Topic = fields[6]
	}
	return trimImportRecord(record)
}

func normalizeImportRecords(records []importWordRecord, defaultTopic string) []addWordRequest {
	result := make([]addWordRequest, 0, len(records))
	for _, record := range records {
		word := record.Word
		if strings.TrimSpace(word) == "" {
			word = record.Text
		}
		note := record.UserNote
		if strings.TrimSpace(note) == "" {
			note = record.Note
		}
		topic := record.Topic
		if strings.TrimSpace(topic) == "" {
			topic = defaultTopic
		}
		normalized := trimImportRecord(addWordRequest{
			Word:        word,
			Translation: record.Translation,
			Explanation: record.Explanation,
			Example:     record.Example,
			UserNote:    note,
			Level:       record.Level,
			Topic:       topic,
		})
		if normalized.Word != "" {
			result = append(result, normalized)
		}
	}
	return result
}

func trimImportRecord(record addWordRequest) addWordRequest {
	record.Word = strings.TrimSpace(record.Word)
	record.Translation = strings.TrimSpace(record.Translation)
	record.Explanation = strings.TrimSpace(record.Explanation)
	record.Example = strings.TrimSpace(record.Example)
	record.UserNote = strings.TrimSpace(record.UserNote)
	record.Level = strings.TrimSpace(record.Level)
	record.Topic = strings.TrimSpace(record.Topic)
	return record
}
