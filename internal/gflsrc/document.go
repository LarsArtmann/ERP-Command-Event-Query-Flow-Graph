package gflsrc

import (
	"slices"
	"strings"
)

type Metadata struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Constraint struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Target struct {
	Feature    string      `json:"feature"`
	Constraint *Constraint `json:"constraint"`
}

type Relationship struct {
	Type    string   `json:"type"`
	Targets []Target `json:"targets"`
}

type Step struct {
	Keyword   string     `json:"keyword"`
	Text      string     `json:"text"`
	Table     [][]string `json:"table"`
	DocString string     `json:"docString"`
}

type Scenario struct {
	Name  string   `json:"name"`
	Tags  []string `json:"tags"`
	Steps []Step   `json:"steps"`
}

type Feature struct {
	ID            string         `json:"id"`
	Metadata      []Metadata     `json:"metadata"`
	Description   string         `json:"description"`
	Relationships []Relationship `json:"relationships"`
	Scenarios     []Scenario     `json:"scenarios"`
}

type Domain struct {
	Name     string     `json:"name"`
	Metadata []Metadata `json:"metadata"`
}

type Document struct {
	Features []Feature `json:"features"`
	Domains  []Domain  `json:"domains"`
}

func (f Feature) Meta(key string) (string, bool) {
	for _, item := range f.Metadata {
		if item.Key == key {
			return item.Value, true
		}
	}

	return "", false
}

func (f Feature) MetadataKeys() []string {
	keys := make([]string, 0, len(f.Metadata))

	for _, item := range f.Metadata {
		keys = append(keys, item.Key)
	}

	return keys
}

func (f Feature) Scenario(name string) (Scenario, bool) {
	for _, scenario := range f.Scenarios {
		if scenario.Name == name {
			return scenario, true
		}
	}

	return Scenario{}, false
}

func (s Scenario) HasTag(tag string) bool {
	return slices.Contains(s.Tags, tag)
}

func (d Domain) Meta(key string) (string, bool) {
	for _, item := range d.Metadata {
		if item.Key == key {
			return item.Value, true
		}
	}

	return "", false
}

func SplitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
