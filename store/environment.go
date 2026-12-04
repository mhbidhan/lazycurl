package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"gorm.io/gorm"
)

// EnvironmentVariable is one reusable key/value pair in an Environment.
type EnvironmentVariable struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Environment is a named set of variables scoped to one collection.
type Environment struct {
	gorm.Model

	CollectionID uint   `gorm:"not null"`
	Name         string `gorm:"not null"`
	Variables    string `gorm:"not null"`
}

// NewEnvironment builds an empty environment ready to save.
func NewEnvironment(name string, collectionID uint) *Environment {
	return &Environment{CollectionID: collectionID, Name: strings.TrimSpace(name), Variables: "{}"}
}

// TableName names the table GORM maps environments to.
func (*Environment) TableName() string { return "environments" }

// NormalizeEnvironment trims names and canonicalizes valid variable JSON to
// object form. Invalid JSON is left for SaveEnvironment to report.
func NormalizeEnvironment(env *Environment) {
	if env == nil {
		return
	}
	env.Name = strings.TrimSpace(env.Name)
	if strings.TrimSpace(env.Variables) == "" {
		env.Variables = "{}"
		return
	}
	vars, err := ParseVariables(env.Variables)
	if err == nil {
		env.Variables = MarshalVariables(vars)
	}
}

// ParseVariables parses strict JSON variable data. Object form maps names to
// string values; array form accepts stable-order EnvironmentVariable rows.
func ParseVariables(raw string) ([]EnvironmentVariable, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []EnvironmentVariable{}, nil
	}

	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("unexpected trailing JSON")
		}
		return nil, err
	}

	switch v := value.(type) {
	case map[string]any:
		if err := checkDuplicateObjectKeys(trimmed); err != nil {
			return nil, err
		}
		return parseVariableObject(v)
	case []any:
		return parseVariableArray(v)
	default:
		return nil, errors.New("variables must be a JSON object or array")
	}
}

func checkDuplicateObjectKeys(raw string) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil
	}
	seen := make(map[string]struct{})
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := tok.(string)
		if !ok {
			return errors.New("invalid variable object")
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate variable name %q", strings.TrimSpace(key))
		}
		seen[key] = struct{}{}
		var discard any
		if err := dec.Decode(&discard); err != nil {
			return err
		}
	}
	return nil
}

func parseVariableObject(v map[string]any) ([]EnvironmentVariable, error) {
	keys := make([]string, 0, len(v))
	for key := range v {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	vars := make([]EnvironmentVariable, 0, len(v))
	for _, key := range keys {
		value, ok := v[key].(string)
		if !ok {
			return nil, fmt.Errorf("value for %q must be a string", key)
		}
		vars = append(vars, EnvironmentVariable{Key: key, Value: value})
	}
	return validateVariables(vars)
}

func parseVariableArray(v []any) ([]EnvironmentVariable, error) {
	vars := make([]EnvironmentVariable, 0, len(v))
	for i, item := range v {
		row, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("variable %d must be an object", i)
		}
		key, keyOK := row["key"].(string)
		value, valueOK := row["value"].(string)
		if !keyOK || !valueOK {
			return nil, fmt.Errorf("variable %d key/value must be strings", i)
		}
		vars = append(vars, EnvironmentVariable{Key: key, Value: value})
	}
	return validateVariables(vars)
}

// MarshalVariables canonicalizes variables to stable JSON object form.
func MarshalVariables(vars []EnvironmentVariable) string {
	obj := make(map[string]string, len(vars))
	for _, variable := range vars {
		key := strings.TrimSpace(variable.Key)
		if key != "" {
			obj[key] = variable.Value
		}
	}
	data, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func validateVariables(vars []EnvironmentVariable) ([]EnvironmentVariable, error) {
	seen := make(map[string]struct{}, len(vars))
	out := make([]EnvironmentVariable, 0, len(vars))
	for _, variable := range vars {
		variable.Key = strings.TrimSpace(variable.Key)
		if variable.Key == "" {
			return nil, errors.New("variable name cannot be empty")
		}
		if _, ok := seen[variable.Key]; ok {
			return nil, fmt.Errorf("duplicate variable name %q", variable.Key)
		}
		seen[variable.Key] = struct{}{}
		out = append(out, variable)
	}
	return out, nil
}

// GetEnvironments returns live environments for a collection in stable order.
func GetEnvironments(db *gorm.DB, collectionID uint) ([]Environment, error) {
	var envs []Environment
	err := db.Where("collection_id = ?", collectionID).Order("name asc, id asc").Find(&envs).Error
	return envs, err
}

// GetEnvironment returns one live environment by ID.
func GetEnvironment(db *gorm.DB, id uint) (*Environment, error) {
	var env Environment
	if err := db.First(&env, id).Error; err != nil {
		return nil, err
	}
	return &env, nil
}

// SaveEnvironment inserts or updates an environment after validating its name,
// collection, and variables.
func SaveEnvironment(db *gorm.DB, env *Environment) error {
	if env == nil {
		return errors.New("environment cannot be nil")
	}
	NormalizeEnvironment(env)
	if env.Name == "" {
		return errors.New("environment name cannot be empty")
	}
	if env.CollectionID == 0 {
		return errors.New("environment collection is required")
	}

	vars, err := ParseVariables(env.Variables)
	if err != nil {
		return err
	}
	env.Variables = MarshalVariables(vars)

	var collection Collection
	if err := db.First(&collection, env.CollectionID).Error; err != nil {
		return err
	}
	if env.ID != 0 {
		var existing Environment
		if err := db.First(&existing, env.ID).Error; err != nil {
			return err
		}
		if existing.CollectionID != env.CollectionID {
			return errors.New("environment cannot move to another collection")
		}
	}

	var nameCount int64
	query := db.Model(&Environment{}).Where("collection_id = ? AND name = ?", env.CollectionID, env.Name)
	if env.ID != 0 {
		query = query.Where("id <> ?", env.ID)
	}
	if err := query.Count(&nameCount).Error; err != nil {
		return err
	}
	if nameCount > 0 {
		return fmt.Errorf("environment name %q already exists in collection", env.Name)
	}
	return db.Save(env).Error
}

// DeleteEnvironment soft-deletes an environment and clears active selection.
func DeleteEnvironment(db *gorm.DB, id uint) error {
	var env Environment
	if err := db.First(&env, id).Error; err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Collection{}).
			Where("id = ? AND active_environment_id = ?", env.CollectionID, id).
			Update("active_environment_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(&env).Error
	})
}

// SetActiveEnvironment selects an environment for a collection or clears it.
func SetActiveEnvironment(db *gorm.DB, collectionID uint, envID *uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var collection Collection
		if err := tx.First(&collection, collectionID).Error; err != nil {
			return err
		}
		if envID != nil {
			var env Environment
			if err := tx.First(&env, *envID).Error; err != nil {
				return err
			}
			if env.CollectionID != collectionID {
				return errors.New("environment does not belong to collection")
			}
		}
		return tx.Model(&collection).Update("active_environment_id", envID).Error
	})
}
