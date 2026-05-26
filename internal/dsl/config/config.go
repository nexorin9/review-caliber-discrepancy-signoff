package config

import (
	"time"

	"review-caliber-discrepancy-signoff/internal/dsl"
)

// CaliberVersion represents a version of a caliber definition
type CaliberVersion struct {
	VersionID     string         // Unique version identifier
	CreatedAt     time.Time      // Creation timestamp
	DepartmentCode string       // Department code this version belongs to
	DiseaseCode    string        // Disease code this version belongs to
	AST            *dsl.CaliberAST // Parsed AST for this version
	Description    string        // Optional description of changes
}

// ConfigStore manages multiple caliber versions
type ConfigStore struct {
	versions     map[string]*CaliberVersion // versionID -> CaliberVersion
	currentVersion string                   // Currently active version ID
	deptVersions map[string][]string        // deptCode -> []versionID (for fast lookup)
	diseaseVersions map[string][]string     // diseaseCode -> []versionID
}

// NewConfigStore creates a new configuration store
func NewConfigStore() *ConfigStore {
	return &ConfigStore{
		versions:         make(map[string]*CaliberVersion),
		currentVersion:   "",
		deptVersions:     make(map[string][]string),
		diseaseVersions:  make(map[string][]string),
	}
}

// RegisterVersion registers a new caliber version
func (cs *ConfigStore) RegisterVersion(version *CaliberVersion) error {
	if version.VersionID == "" {
		return ErrInvalidVersionID
	}
	if version.AST == nil {
		return ErrInvalidAST
	}

	cs.versions[version.VersionID] = version

	// Index by department
	if version.DepartmentCode != "" {
		cs.deptVersions[version.DepartmentCode] = append(
			cs.deptVersions[version.DepartmentCode],
			version.VersionID,
		)
	}

	// Index by disease
	if version.DiseaseCode != "" {
		cs.diseaseVersions[version.DiseaseCode] = append(
			cs.diseaseVersions[version.DiseaseCode],
			version.VersionID,
		)
	}

	// Auto-set as current if first version
	if cs.currentVersion == "" {
		cs.currentVersion = version.VersionID
	}

	return nil
}

// GetVersion retrieves a specific version by ID
func (cs *ConfigStore) GetVersion(versionID string) (*CaliberVersion, error) {
	version, exists := cs.versions[versionID]
	if !exists {
		return nil, ErrVersionNotFound
	}
	return version, nil
}

// ListVersions returns all versions for a department and disease code
func (cs *ConfigStore) ListVersions(deptCode, diseaseCode string) []*CaliberVersion {
	result := make([]*CaliberVersion, 0)

	// Find versions matching both criteria
	for _, v := range cs.versions {
		if deptCode != "" && v.DepartmentCode != deptCode {
			continue
		}
		if diseaseCode != "" && v.DiseaseCode != diseaseCode {
			continue
		}
		result = append(result, v)
	}

	return result
}

// GetCurrentVersion returns the currently active version
func (cs *ConfigStore) GetCurrentVersion() (*CaliberVersion, error) {
	if cs.currentVersion == "" {
		return nil, ErrNoCurrentVersion
	}
	return cs.GetVersion(cs.currentVersion)
}

// SetCurrentVersion sets the active version
func (cs *ConfigStore) SetCurrentVersion(versionID string) error {
	if _, exists := cs.versions[versionID]; !exists {
		return ErrVersionNotFound
	}
	cs.currentVersion = versionID
	return nil
}

// GetLatestVersion returns the most recently created version for a department/disease
func (cs *ConfigStore) GetLatestVersion(deptCode, diseaseCode string) (*CaliberVersion, error) {
	versions := cs.ListVersions(deptCode, diseaseCode)
	if len(versions) == 0 {
		return nil, ErrVersionNotFound
	}

	latest := versions[0]
	for _, v := range versions[1:] {
		if v.CreatedAt.After(latest.CreatedAt) {
			latest = v
		}
	}
	return latest, nil
}

// ListAllVersions returns all registered versions
func (cs *ConfigStore) ListAllVersions() []*CaliberVersion {
	result := make([]*CaliberVersion, 0, len(cs.versions))
	for _, v := range cs.versions {
		result = append(result, v)
	}
	return result
}