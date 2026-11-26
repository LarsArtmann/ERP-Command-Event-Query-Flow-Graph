package universe

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kaptinlin/jsonschema"
)

const fileScheme = "file"

func unmarshalMap(data []byte, target *map[string]any) error {
	return json.Unmarshal(data, target)
}

func ValidateExample(root string, message Message) []string {
	if message.Example == nil {
		return []string{"example.json is missing or not valid JSON"}
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultBaseURI = (&url.URL{Scheme: fileScheme, Path: filepath.Join(root, message.Path)}).String()
	allowed := filepath.Join(root, SchemasDir) + string(filepath.Separator)

	compiler.Loaders[fileScheme] = func(location string) (io.ReadCloser, error) {
		path := filepath.Clean(strings.TrimPrefix(location, fileScheme+"://"))

		if !strings.HasPrefix(path, allowed) {
			return nil, fmt.Errorf("reference outside %s: %s", SchemasDir, path)
		}

		return os.Open(path)
	}

	data, err := os.ReadFile(filepath.Join(root, message.Path))
	if err != nil {
		return []string{err.Error()}
	}

	schema, err := compiler.Compile(data)
	if err != nil {
		return []string{fmt.Sprintf("schema does not compile: %v", err)}
	}

	result := schema.Validate(message.Example)
	if result.IsValid() {
		return nil
	}

	problems := make([]string, 0, len(result.Errors))

	for _, problem := range result.DetailedErrors() {
		problems = append(problems, problem)
	}

	slices.Sort(problems)

	return problems
}
