package gflsrc

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	domainPattern  = regexp.MustCompile(`^Domain:\s*([A-Za-z_][A-Za-z0-9_]*)\s*$`)
	featurePattern = regexp.MustCompile(`^Feature:\s*([A-Za-z_][A-Za-z0-9_]*)\s*$`)
	scenarioP      = regexp.MustCompile(`^Scenario:\s*(.*?)\s*$`)
)

type File struct {
	Path         string
	Domain       string
	DomainLine   int
	FeatureLines map[string]int
	Lines        []string
	Features     []Feature
	DomainMeta   []Metadata
}

type Sources struct {
	Files []File
}

func Load(root string) (Sources, error) {
	modelDir := filepath.Join(root, "model")

	paths, err := findFiles(modelDir)
	if err != nil {
		return Sources{}, err
	}

	if len(paths) == 0 {
		return Sources{}, fmt.Errorf("no .gfl files under %s", modelDir)
	}

	sources := Sources{Files: make([]File, 0, len(paths))}

	for _, path := range paths {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return Sources{}, err
		}

		file, err := scan(filepath.ToSlash(relative), path)
		if err != nil {
			return Sources{}, err
		}

		sources.Files = append(sources.Files, file)
	}

	return sources, nil
}

func findFiles(modelDir string) ([]string, error) {
	var paths []string

	err := filepath.WalkDir(modelDir, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir():
			if entry.Name() == "build" || strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
		case filepath.Ext(path) == ".gfl":
			paths = append(paths, path)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read model directory %s: %w", modelDir, err)
	}

	slices.Sort(paths)

	return paths, nil
}

func scan(relative, path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("read %s: %w", relative, err)
	}

	file := File{
		Path:         relative,
		FeatureLines: map[string]int{},
		Lines:        strings.Split(string(data), "\n"),
	}

	for index, line := range file.Lines {
		lineNumber := index + 1

		if match := domainPattern.FindStringSubmatch(line); match != nil && file.Domain == "" {
			file.Domain = match[1]
			file.DomainLine = lineNumber

			continue
		}

		if match := featurePattern.FindStringSubmatch(line); match != nil {
			file.FeatureLines[match[1]] = lineNumber
		}
	}

	return file, nil
}

func (s Sources) Merged() []byte {
	var buffer bytes.Buffer

	for _, file := range s.Files {
		buffer.WriteString("# ---- ")
		buffer.WriteString(file.Path)
		buffer.WriteString(" ----\n")
		buffer.WriteString(strings.TrimRight(strings.Join(file.Lines, "\n"), "\n"))
		buffer.WriteString("\n\n")
	}

	return buffer.Bytes()
}

func (s *Sources) Attach(document Document) error {
	if err := s.attachDomains(document.Domains); err != nil {
		return err
	}

	return s.attachFeatures(document.Features)
}

func (s *Sources) attachDomains(domains []Domain) error {
	var contextFiles []int

	for index, file := range s.Files {
		if file.Domain != "" {
			contextFiles = append(contextFiles, index)
		}
	}

	if len(contextFiles) != len(domains) {
		return fmt.Errorf("gfl exported %d Domain statements, the files declare %d", len(domains), len(contextFiles))
	}

	for i, index := range contextFiles {
		if s.Files[index].Domain != domains[i].Name {
			return fmt.Errorf("%s declares Domain %s, gfl exported %s", s.Files[index].Path, s.Files[index].Domain, domains[i].Name)
		}

		s.Files[index].DomainMeta = domains[i].Metadata
	}

	return nil
}

func (s *Sources) attachFeatures(features []Feature) error {
	cursor := 0

	for index := range s.Files {
		consumed, err := attachFileFeatures(&s.Files[index], features[cursor:])
		if err != nil {
			return err
		}

		cursor += consumed
	}

	if cursor != len(features) {
		return fmt.Errorf("gfl exported %d features, the files declare %d", len(features), cursor)
	}

	return nil
}

func attachFileFeatures(file *File, features []Feature) (int, error) {
	ids := make([]string, 0, len(file.FeatureLines))

	for id := range file.FeatureLines {
		ids = append(ids, id)
	}

	slices.SortFunc(ids, func(a, b string) int { return file.FeatureLines[a] - file.FeatureLines[b] })

	if len(ids) > len(features) {
		return 0, fmt.Errorf("%s declares %d features, gfl exported only %d from here on", file.Path, len(ids), len(features))
	}

	for offset, id := range ids {
		if features[offset].ID != id {
			return 0, fmt.Errorf("%s: feature %d is %s in the file and %s in the gfl export", file.Path, offset+1, id, features[offset].ID)
		}
	}

	file.Features = features[:len(ids)]

	return len(ids), nil
}

func (s Sources) FileOf(featureID string) (File, bool) {
	for _, file := range s.Files {
		for _, feature := range file.Features {
			if feature.ID == featureID {
				return file, true
			}
		}
	}

	return File{}, false
}

func (f File) FeatureLine(featureID string) int {
	return f.FeatureLines[featureID]
}

func (f File) ScenarioLine(featureID, scenarioName string) int {
	start := f.FeatureLines[featureID]
	if start == 0 {
		return 0
	}

	for index := start; index < len(f.Lines); index++ {
		line := f.Lines[index]

		if featurePattern.MatchString(line) {
			return 0
		}

		if match := scenarioP.FindStringSubmatch(line); match != nil && match[1] == scenarioName {
			return index + 1
		}
	}

	return 0
}

func (f File) RelationshipLines(featureID, relationshipType string) []int {
	start := f.FeatureLines[featureID]
	if start == 0 {
		return nil
	}

	prefix := relationshipType + ":"
	var lines []int

	for index := start; index < len(f.Lines); index++ {
		line := f.Lines[index]

		if featurePattern.MatchString(line) || scenarioP.MatchString(line) {
			break
		}

		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			lines = append(lines, index+1)
		}
	}

	return lines
}

func (f File) StepLine(featureID, scenarioName, keyword, text string) int {
	start := f.ScenarioLine(featureID, scenarioName)
	if start == 0 {
		return start
	}

	wanted := keyword + " " + text

	for index := start; index < len(f.Lines); index++ {
		line := f.Lines[index]

		if featurePattern.MatchString(line) || scenarioP.MatchString(line) {
			return start
		}

		if strings.TrimSpace(line) == wanted {
			return index + 1
		}
	}

	return start
}
