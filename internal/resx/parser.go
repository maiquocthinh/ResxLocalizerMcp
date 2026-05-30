package resx

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type DataEntry struct {
	Name    string
	Value   string
	Comment string
}

type resxRoot struct {
	XMLName xml.Name    `xml:"root"`
	Data    []resxData  `xml:"data"`
}

type resxData struct {
	Name    string `xml:"name,attr"`
	Value   string `xml:"value"`
	Comment string `xml:"comment"`
}

func GetDataElements(path string) ([]DataEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var root resxRoot
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	entries := make([]DataEntry, 0, len(root.Data))
	for _, d := range root.Data {
		if d.Name == "" {
			continue
		}
		entries = append(entries, DataEntry{
			Name:    d.Name,
			Value:   d.Value,
			Comment: d.Comment,
		})
	}
	return entries, nil
}

func GetExistingKeys(path, prefix string) (map[int]bool, int, error) {
	entries, err := GetDataElements(path)
	if err != nil {
		return nil, 0, err
	}

	keys := make(map[int]bool)
	maxKey := 0

	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name, prefix) {
			continue
		}
		num, err := strconv.Atoi(entry.Name[len(prefix):])
		if err != nil {
			continue
		}
		keys[num] = true
		if num > maxKey {
			maxKey = num
		}
	}

	return keys, maxKey, nil
}

func TryParseKey(key, prefix string) (int, bool) {
	if !strings.HasPrefix(key, prefix) {
		return 0, false
	}
	num, err := strconv.Atoi(key[len(prefix):])
	if err != nil {
		return 0, false
	}
	return num, true
}

func ParseKey(key, prefix string) (int, error) {
	num, ok := TryParseKey(key, prefix)
	if !ok {
		return 0, fmt.Errorf("'%s' is not a valid key for prefix '%s'", key, prefix)
	}
	return num, nil
}
