package universe

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/finding"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/naming"
	catalogschema "github.com/larsartmann/go-cqrs-lite/catalog/v4/schema"
)

const (
	SchemaFile  = "schema.json"
	ExampleFile = "example.json"
	CommonDir   = "common"
	SchemasDir  = "schemas"
	partsInPath = 4
	titleKey    = "title"
	summaryKey  = "description"
)

var kindDirs = map[model.NodeKind]string{
	model.KindCommand: "commands",
	model.KindEvent:   "events",
	model.KindQuery:   "queries",
}

type Message struct {
	Ref         model.Ref
	Path        string
	ExamplePath string
	Title       string
	Summary     string
	Example     []byte
	Schema      *catalogschema.Schema
}

type Universe struct {
	messages map[model.Ref]Message
}

func Empty() Universe {
	return Universe{messages: map[model.Ref]Message{}}
}

func (u Universe) Get(ref model.Ref) (Message, bool) {
	message, ok := u.messages[ref]

	return message, ok
}

func (u Universe) Refs() []model.Ref {
	refs := make([]model.Ref, 0, len(u.messages))

	for ref := range u.messages {
		refs = append(refs, ref)
	}

	slices.SortFunc(refs, func(a, b model.Ref) int {
		if a.Kind != b.Kind {
			return strings.Compare(string(a.Kind), string(b.Kind))
		}

		return strings.Compare(a.ID, b.ID)
	})

	return refs
}

func DisplayTitle(kind model.NodeKind, message Message) string {
	if message.Title != "" {
		return message.Title
	}

	return naming.MessageTitle(string(kind), message.Ref.ID)
}

func Load(root string) (Universe, []finding.Finding) {
	var findings []finding.Finding

	messages := map[model.Ref]Message{}

	err := filepath.WalkDir(filepath.Join(root, SchemasDir), func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() || entry.Name() != SchemaFile:
			return nil
		}

		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}

		message, loaded := loadMessage(root, filepath.ToSlash(relative))
		findings = append(findings, loaded...)

		if message.Ref.ID != "" {
			messages[message.Ref] = message
		}

		return nil
	})
	if err != nil {
		findings = append(findings, finding.Finding{
			Rule: "C70", Severity: finding.Error, File: SchemasDir, Message: fmt.Sprintf("read schemas: %v", err),
		})
	}

	return Universe{messages: messages}, findings
}

func loadMessage(root, relative string) (Message, []finding.Finding) {
	parts := strings.Split(relative, "/")
	if len(parts) != partsInPath || parts[0] != SchemasDir {
		return Message{}, []finding.Finding{{
			Rule: "C74", Severity: finding.Error, File: relative,
			Message: "a schema lives at schemas/<commands|events|queries>/<message id>/schema.json",
		}}
	}

	kind := kindOf(parts[1])
	if kind == "" {
		return Message{}, []finding.Finding{{
			Rule: "C74", Severity: finding.Error, File: relative,
			Message: fmt.Sprintf("unknown folder %q: use commands, events or queries", parts[1]),
		}}
	}

	message := Message{Ref: model.Ref{Kind: kind, ID: parts[2]}, Path: relative}

	data, err := os.ReadFile(filepath.Join(root, relative))
	if err != nil {
		return message, []finding.Finding{{Rule: "C71", Severity: finding.Error, File: relative, Message: err.Error()}}
	}

	var raw map[string]any

	if err := json.Unmarshal(data, &raw); err != nil {
		return message, []finding.Finding{{
			Rule: "C71", Severity: finding.Error, File: relative, Message: fmt.Sprintf("not a JSON object: %v", err),
		}}
	}

	message.Title, _ = raw[titleKey].(string)
	message.Summary, _ = raw[summaryKey].(string)

	converter := &converter{root: root, file: relative, dir: filepath.Dir(filepath.Join(root, relative)), cache: map[string]map[string]any{}}
	converter.checkDocument(raw)

	if property := converter.property(raw, 0); property != nil {
		message.Schema = &catalogschema.Schema{
			Type:       property.Type,
			Properties: property.Properties,
			Required:   property.Required,
		}
	}

	message.Example, message.ExamplePath = readExample(root, relative, parts[2])

	return message, converter.findings
}

func readExample(root, relative, id string) ([]byte, string) {
	path := filepath.Join(filepath.Dir(relative), ExampleFile)

	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return nil, ""
	}

	var value any

	if err := json.Unmarshal(data, &value); err != nil {
		return nil, path
	}

	normalized, err := json.Marshal(value)
	if err != nil {
		return nil, path
	}

	return normalized, path
}

func kindOf(dir string) model.NodeKind {
	for kind, name := range kindDirs {
		if name == dir {
			return kind
		}
	}

	return ""
}
