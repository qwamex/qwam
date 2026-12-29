package config

import (
	"bytes"
	"encoding/json"
	"os"
)

type ContextField struct {
	Require     bool   `json:"require"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Placeholder string `json:"placeholder"`
	Context     string `json:"context,omitempty"`
}

type ContextSection struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Version     string                   `json:"version"`
	Fields      map[string]*ContextField `json:"fields"`
}

type ProjectContextSchema struct {
	Sections     map[string]*ContextSection
	SectionOrder []string
	FieldOrder   map[string][]string
}

func LoadProjectContextSchema() (*ProjectContextSchema, error) {
	data, err := os.ReadFile("configs/project.context.json")
	if err != nil {
		return nil, err
	}
	sections := map[string]*ContextSection{}
	if err := json.Unmarshal(data, &sections); err != nil {
		return nil, err
	}
	sectionOrder, fieldOrder, err := extractOrder(data)
	if err != nil {
		return nil, err
	}
	return &ProjectContextSchema{
		Sections:     sections,
		SectionOrder: sectionOrder,
		FieldOrder:   fieldOrder,
	}, nil
}

func extractOrder(data []byte) ([]string, map[string][]string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, nil, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, nil, nil
	}

	var sectionOrder []string
	fieldOrder := map[string][]string{}

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, nil, err
		}
		sectionKey, _ := keyTok.(string)
		sectionOrder = append(sectionOrder, sectionKey)

		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, nil, err
		}

		var sec struct {
			Fields json.RawMessage `json:"fields"`
		}
		if err := json.Unmarshal(raw, &sec); err != nil {
			return nil, nil, err
		}
		if len(sec.Fields) == 0 {
			fieldOrder[sectionKey] = nil
			continue
		}

		fdec := json.NewDecoder(bytes.NewReader(sec.Fields))
		ftok, err := fdec.Token()
		if err != nil {
			return nil, nil, err
		}
		if delim, ok := ftok.(json.Delim); !ok || delim != '{' {
			fieldOrder[sectionKey] = nil
			continue
		}

		var keys []string
		for fdec.More() {
			k, err := fdec.Token()
			if err != nil {
				return nil, nil, err
			}
			if ks, ok := k.(string); ok {
				keys = append(keys, ks)
			}
			var skip json.RawMessage
			if err := fdec.Decode(&skip); err != nil {
				return nil, nil, err
			}
		}
		fieldOrder[sectionKey] = keys
	}

	return sectionOrder, fieldOrder, nil
}
