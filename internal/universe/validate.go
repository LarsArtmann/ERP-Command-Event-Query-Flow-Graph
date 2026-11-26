package universe

import (
	"encoding/json/v2"
	"fmt"
	"io"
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

	data, err := os.ReadFile(filepath.Join(root, message.Path))
	if err != nil {
		return []string{err.Error()}
	}

	compiler := jsonschema.NewCompiler()
	loader := fileLoader(root, message.Path)

	compiler.Loaders[""] = loader
	compiler.Loaders[fileScheme] = loader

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

func fileLoader(root, schemaPath string) func(string) (io.ReadCloser, error) {
	allowed := filepath.Join(root, SchemasDir) + string(filepath.Separator)
	bases := []string{filepath.Dir(filepath.Join(root, schemaPath)), filepath.Join(root, SchemasDir, CommonDir)}

	return func(location string) (io.ReadCloser, error) {
		file, _, _ := strings.Cut(location, "#")

		for _, base := range bases {
			path := filepath.Clean(filepath.Join(base, file))
			if !strings.HasPrefix(path, allowed) {
				continue
			}

			if _, err := os.Stat(path); err == nil {
				return os.Open(path)
			}
		}

		return nil, fmt.Errorf("reference %q does not resolve inside %s", location, SchemasDir)
	}
}
