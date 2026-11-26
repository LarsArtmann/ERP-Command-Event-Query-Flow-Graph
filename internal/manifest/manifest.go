package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/go-faster/yaml"
	"github.com/larsartmann/erp-command-event-query-flow-graph/internal/model"
)

var semverPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type Versions struct {
	Service string `yaml:"service" json:"service"`
	Message string `yaml:"message" json:"message"`
}

type Manifest struct {
	System   model.System    `yaml:"system" json:"system"`
	Versions Versions        `yaml:"versions" json:"versions"`
	Groups   []model.Group   `yaml:"groups" json:"groups"`
	Contexts []model.Context `yaml:"contexts" json:"contexts"`
	Teams    []model.Team    `yaml:"teams" json:"teams"`
}

func Load(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest %s: %w", path, err)
	}

	var manifest Manifest

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest %s: %w", path, err)
	}

	if err := manifest.Validate(); err != nil {
		return Manifest{}, fmt.Errorf("invalid manifest %s: %w", path, err)
	}

	manifest.Contexts = withContextTeams(manifest)

	return manifest, nil
}

func (m Manifest) Validate() error {
	var errs []error

	errs = append(errs, validateSystem(m.System)...)
	errs = append(errs, validateVersions(m.Versions)...)

	teams := index("team", m.Teams, func(t model.Team) string { return t.ID }, &errs)
	groups := index("group", m.Groups, func(g model.Group) string { return g.ID }, &errs)

	for _, group := range m.Groups {
		if group.Summary == "" {
			errs = append(errs, fmt.Errorf("group %s has no summary", group.ID))
		}

		if group.Team != "" {
			if _, ok := teams[group.Team]; !ok {
				errs = append(errs, fmt.Errorf("group %s names unknown team %q", group.ID, group.Team))
			}
		}
	}

	for _, team := range m.Teams {
		if team.Summary == "" {
			errs = append(errs, fmt.Errorf("team %s has no summary", team.ID))
		}
	}

	seenContexts := map[string]bool{}

	for _, context := range m.Contexts {
		if seenContexts[context.ID] {
			errs = append(errs, fmt.Errorf("duplicate context %s", context.ID))

			continue
		}

		seenContexts[context.ID] = true

		if _, ok := groups[context.Group]; !ok {
			errs = append(errs, fmt.Errorf("context %s names unknown group %q", context.ID, context.Group))
		}

		if context.Ring < 1 {
			errs = append(errs, fmt.Errorf("context %s has ring %d, rings start at 1", context.ID, context.Ring))
		}

		if context.Team != "" {
			if _, ok := teams[context.Team]; !ok {
				errs = append(errs, fmt.Errorf("context %s names unknown team %q", context.ID, context.Team))
			}
		}
	}

	return errors.Join(errs...)
}

func validateSystem(system model.System) []error {
	var errs []error

	if system.Name == "" {
		errs = append(errs, errors.New("system.name is required"))
	}

	if system.Title == "" {
		errs = append(errs, errors.New("system.title is required"))
	}

	if system.Tagline == "" {
		errs = append(errs, errors.New("system.tagline is required"))
	}

	if system.Summary == "" {
		errs = append(errs, errors.New("system.summary is required"))
	}

	if !semverPattern.MatchString(system.Version) {
		errs = append(errs, fmt.Errorf("system.version %q is not semantic version MAJOR.MINOR.PATCH", system.Version))
	}

	return errs
}

func validateVersions(versions Versions) []error {
	var errs []error

	if !semverPattern.MatchString(versions.Service) {
		errs = append(errs, fmt.Errorf("versions.service %q is not semantic version MAJOR.MINOR.PATCH", versions.Service))
	}

	if !semverPattern.MatchString(versions.Message) {
		errs = append(errs, fmt.Errorf("versions.message %q is not semantic version MAJOR.MINOR.PATCH", versions.Message))
	}

	return errs
}

func index[T any](label string, items []T, key func(T) string, errs *[]error) map[string]T {
	result := make(map[string]T, len(items))

	for _, item := range items {
		id := key(item)

		if id == "" {
			*errs = append(*errs, fmt.Errorf("%s without id", label))

			continue
		}

		if _, exists := result[id]; exists {
			*errs = append(*errs, fmt.Errorf("duplicate %s %s", label, id))
		}

		result[id] = item
	}

	return result
}

func (m Manifest) Group(id string) (model.Group, bool) {
	for _, group := range m.Groups {
		if group.ID == id {
			return group, true
		}
	}

	return model.Group{}, false
}

func (m Manifest) Context(id string) (model.Context, bool) {
	for _, context := range m.Contexts {
		if context.ID == id {
			return context, true
		}
	}

	return model.Context{}, false
}

func (m Manifest) Team(id string) (model.Team, bool) {
	for _, team := range m.Teams {
		if team.ID == id {
			return team, true
		}
	}

	return model.Team{}, false
}

func withContextTeams(manifest Manifest) []model.Context {
	contexts := make([]model.Context, 0, len(manifest.Contexts))

	for _, context := range manifest.Contexts {
		if context.Team == "" {
			if group, ok := manifest.Group(context.Group); ok {
				context.Team = group.Team
			}
		}

		contexts = append(contexts, context)
	}

	return contexts
}
