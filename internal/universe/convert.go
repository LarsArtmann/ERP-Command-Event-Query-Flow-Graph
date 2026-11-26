package universe

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/finding"
	catalogschema "github.com/larsartmann/go-cqrs-lite/catalog/v4/schema"
)

const maxDepth = 12

type converter struct {
	root     string
	file     string
	dir      string
	cache    map[string]map[string]any
	findings []finding.Finding
}

var supportedTypes = []catalogschema.Type{
	catalogschema.TypeString, catalogschema.TypeObject, catalogschema.TypeInteger,
	catalogschema.TypeNumber, catalogschema.TypeBoolean, catalogschema.TypeArray,
}

func (c *converter) checkDocument(raw map[string]any) {
	if summary, _ := raw[summaryKey].(string); strings.TrimSpace(summary) == "" {
		c.add("C71", "the schema has no description: it becomes the summary of the message in the catalog")
	}

	if title, _ := raw[titleKey].(string); strings.TrimSpace(title) == "" {
		c.add("C71", "the schema has no title: it becomes the name of the message in the catalog")
	}

	if slices.ContainsFunc([]string{"allOf", "oneOf", "anyOf", "not"}, func(key string) bool {
		_, present := raw[key]

		return present
	}) {
		c.add("C76", "allOf, oneOf, anyOf and not are not supported: the catalog cannot show them")
	}
}

func (c *converter) property(node map[string]any, depth int) *catalogschema.Property {
	if depth > maxDepth {
		c.add("C76", fmt.Sprintf("the schema nests deeper than %d levels", maxDepth))

		return nil
	}

	if ref, ok := node["$ref"].(string); ok {
		resolved := c.resolve(ref)
		if resolved == nil {
			return nil
		}

		property := c.property(resolved, depth+1)
		if property != nil {
			if description, ok := node[summaryKey].(string); ok && description != "" {
				property.Description = description
			}
		}

		return property
	}

	property := &catalogschema.Property{}

	if !c.checkType(node, property) {
		return nil
	}

	c.copyScalars(node, property)

	if property.Type == catalogschema.TypeObject {
		c.copyObject(node, property, depth)
	}

	if property.Type == catalogschema.TypeArray {
		c.copyArray(node, property, depth)
	}

	return property
}

func (c *converter) checkType(node map[string]any, property *catalogschema.Property) bool {
	switch value := node["type"].(type) {
	case string:
		property.Type = catalogschema.Type(value)

		if !slices.Contains(supportedTypes, property.Type) {
			c.add("C76", fmt.Sprintf("type %q is not supported: use string, integer, number, boolean, object or array", value))

			return false
		}
	case nil:
		c.add("C72", "the schema has no type")

		return false
	default:
		c.add("C76", "a union of types is not supported: the catalog cannot show it")

		return false
	}

	return true
}

func (c *converter) copyScalars(node map[string]any, property *catalogschema.Property) {
	property.Description, _ = node[summaryKey].(string)
	property.Format, _ = node["format"].(string)
	property.Pattern, _ = node["pattern"].(string)

	if enum, ok := node["enum"].([]any); ok {
		property.Enum = c.enum(enum)
	}

	if value, ok := node["default"]; ok && value != nil {
		property.Default = scalar(value)
	}

	if deprecated, ok := node["deprecated"].(bool); ok && deprecated {
		property.Deprecated = true
	}
}

func (c *converter) enum(values []any) []string {
	result := make([]string, 0, len(values))

	for _, value := range values {
		text, isString := value.(string)
		if !isString {
			c.add("C76", "only string enums are supported: the catalog cannot show other enum values")

			return nil
		}

		result = append(result, text)
	}

	return result
}

func scalar(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return fmt.Sprintf("%v", typed)
	}
}

func (c *converter) copyObject(node map[string]any, property *catalogschema.Property, depth int) {
	properties, _ := node["properties"].(map[string]any)

	if len(properties) == 0 {
		c.add("C72", "an object has at least one property")

		return
	}

	property.Properties = make(map[string]catalogschema.Property, len(properties))

	for name, raw := range properties {
		child, ok := raw.(map[string]any)
		if !ok {
			c.add("C72", fmt.Sprintf("property %s is not a schema", name))

			continue
		}

		converted := c.property(child, depth+1)
		if converted == nil {
			continue
		}

		if converted.Description == "" {
			c.add("C75", fmt.Sprintf("property %s has no description", name))
		}

		property.Properties[name] = *converted
	}

	c.copyRequired(node, property)
}

func (c *converter) copyRequired(node map[string]any, property *catalogschema.Property) {
	required, _ := node["required"].([]any)

	for _, value := range required {
		name, ok := value.(string)
		if !ok {
			continue
		}

		if _, present := property.Properties[name]; !present {
			c.add("C72", fmt.Sprintf("required field %s is not a property", name))

			continue
		}

		property.Required = append(property.Required, name)
	}

	slices.Sort(property.Required)
}

func (c *converter) copyArray(node map[string]any, property *catalogschema.Property, depth int) {
	items, ok := node["items"].(map[string]any)
	if !ok {
		c.add("C72", "an array declares its items")

		return
	}

	property.Items = c.property(items, depth+1)
}

func (c *converter) resolve(ref string) map[string]any {
	file, fragment, _ := strings.Cut(ref, "#")

	if file == "" {
		return pointer(c.document(), fragment)
	}

	absolute := filepath.Clean(filepath.Join(c.dir, file))

	relative, relErr := filepath.Rel(c.root, absolute)
	if relErr != nil || !strings.HasPrefix(filepath.ToSlash(relative)+"/", SchemasDir+"/"+CommonDir+"/") {
		c.add("C76", fmt.Sprintf("reference %q must point into schemas/%s/", ref, CommonDir))

		return nil
	}

	loaded, ok := c.cache[absolute]
	if !ok {
		data, err := os.ReadFile(absolute)
		if err != nil {
			c.add("C76", fmt.Sprintf("reference %q cannot be read: %v", ref, err))

			return nil
		}

		if err := unmarshalMap(data, &loaded); err != nil {
			c.add("C76", fmt.Sprintf("reference %q is not JSON: %v", ref, err))

			return nil
		}

		c.cache[absolute] = loaded
	}

	return pointer(loaded, fragment)
}

func (c *converter) document() map[string]any {
	if _, ok := c.cache[c.file]; !ok {
		data, _ := os.ReadFile(filepath.Join(c.root, c.file))

		var raw map[string]any

		_ = unmarshalMap(data, &raw)

		c.cache[c.file] = raw
	}

	return c.cache[c.file]
}

func pointer(node map[string]any, fragment string) map[string]any {
	target := node

	for _, step := range strings.Split(strings.TrimPrefix(fragment, "/"), "/") {
		if step == "" {
			continue
		}

		child, ok := target[step].(map[string]any)
		if !ok {
			return nil
		}

		target = child
	}

	return target
}

func (c *converter) add(rule, message string) {
	c.findings = append(c.findings, finding.Finding{Rule: rule, Severity: finding.Error, File: c.file, Message: message})
}
