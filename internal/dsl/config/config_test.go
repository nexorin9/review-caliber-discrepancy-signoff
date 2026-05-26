package config

import (
	"testing"
	"time"

	"review-caliber-discrepancy-signoff/internal/dsl"
)

func TestNewConfigStore(t *testing.T) {
	cs := NewConfigStore()
	if cs.versions == nil {
		t.Error("versions map should be initialized")
	}
	if cs.currentVersion != "" {
		t.Error("currentVersion should be empty initially")
	}
}

func TestRegisterVersion(t *testing.T) {
	cs := NewConfigStore()

	// Create a valid caliber version
	version := &CaliberVersion{
		VersionID:      "v1.0",
		CreatedAt:      time.Now(),
		DepartmentCode: "D001",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
		Description:    "Initial version",
	}

	err := cs.RegisterVersion(version)
	if err != nil {
		t.Errorf("RegisterVersion failed: %v", err)
	}

	// Verify version is stored
	retrieved, err := cs.GetVersion("v1.0")
	if err != nil {
		t.Errorf("GetVersion failed: %v", err)
	}
	if retrieved.VersionID != "v1.0" {
		t.Errorf("Expected version ID v1.0, got %s", retrieved.VersionID)
	}
}

func TestRegisterVersion_EmptyID(t *testing.T) {
	cs := NewConfigStore()

	version := &CaliberVersion{
		VersionID: "",
		AST:       &dsl.CaliberAST{},
	}

	err := cs.RegisterVersion(version)
	if err != ErrInvalidVersionID {
		t.Errorf("Expected ErrInvalidVersionID, got %v", err)
	}
}

func TestRegisterVersion_NilAST(t *testing.T) {
	cs := NewConfigStore()

	version := &CaliberVersion{
		VersionID: "v1.0",
		AST:       nil,
	}

	err := cs.RegisterVersion(version)
	if err != ErrInvalidAST {
		t.Errorf("Expected ErrInvalidAST, got %v", err)
	}
}

func TestGetVersion_NotFound(t *testing.T) {
	cs := NewConfigStore()

	_, err := cs.GetVersion("nonexistent")
	if err != ErrVersionNotFound {
		t.Errorf("Expected ErrVersionNotFound, got %v", err)
	}
}

func TestGetCurrentVersion_NoVersion(t *testing.T) {
	cs := NewConfigStore()

	_, err := cs.GetCurrentVersion()
	if err != ErrNoCurrentVersion {
		t.Errorf("Expected ErrNoCurrentVersion, got %v", err)
	}
}

func TestGetCurrentVersion_AfterRegister(t *testing.T) {
	cs := NewConfigStore()

	version := &CaliberVersion{
		VersionID:      "v1.0",
		CreatedAt:      time.Now(),
		DepartmentCode: "D001",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
	}

	cs.RegisterVersion(version)

	current, err := cs.GetCurrentVersion()
	if err != nil {
		t.Errorf("GetCurrentVersion failed: %v", err)
	}
	if current.VersionID != "v1.0" {
		t.Errorf("Expected current version v1.0, got %s", current.VersionID)
	}
}

func TestSetCurrentVersion(t *testing.T) {
	cs := NewConfigStore()

	// Register two versions
	v1 := &CaliberVersion{
		VersionID:      "v1.0",
		CreatedAt:      time.Now(),
		DepartmentCode: "D001",
		AST:            &dsl.CaliberAST{},
	}
	v2 := &CaliberVersion{
		VersionID:      "v2.0",
		CreatedAt:      time.Now(),
		DepartmentCode: "D001",
		AST:            &dsl.CaliberAST{},
	}

	cs.RegisterVersion(v1)
	cs.RegisterVersion(v2)

	// Set v2.0 as current
	err := cs.SetCurrentVersion("v2.0")
	if err != nil {
		t.Errorf("SetCurrentVersion failed: %v", err)
	}

	current, _ := cs.GetCurrentVersion()
	if current.VersionID != "v2.0" {
		t.Errorf("Expected current version v2.0, got %s", current.VersionID)
	}
}

func TestSetCurrentVersion_NotFound(t *testing.T) {
	cs := NewConfigStore()

	err := cs.SetCurrentVersion("nonexistent")
	if err != ErrVersionNotFound {
		t.Errorf("Expected ErrVersionNotFound, got %v", err)
	}
}

func TestListVersions(t *testing.T) {
	cs := NewConfigStore()

	// Register versions with different department/disease codes
	v1 := &CaliberVersion{
		VersionID:      "v1.0",
		CreatedAt:      time.Now(),
		DepartmentCode: "D001",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
	}
	v2 := &CaliberVersion{
		VersionID:      "v2.0",
		CreatedAt:      time.Now().Add(time.Hour),
		DepartmentCode: "D001",
		DiseaseCode:    "C002",
		AST:            &dsl.CaliberAST{},
	}
	v3 := &CaliberVersion{
		VersionID:      "v3.0",
		CreatedAt:      time.Now().Add(2 * time.Hour),
		DepartmentCode: "D002",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
	}

	cs.RegisterVersion(v1)
	cs.RegisterVersion(v2)
	cs.RegisterVersion(v3)

	// List all versions for D001
	d001Versions := cs.ListVersions("D001", "")
	if len(d001Versions) != 2 {
		t.Errorf("Expected 2 versions for D001, got %d", len(d001Versions))
	}

	// List all versions for C001
	c001Versions := cs.ListVersions("", "C001")
	if len(c001Versions) != 2 {
		t.Errorf("Expected 2 versions for C001, got %d", len(c001Versions))
	}

	// List versions matching both D001 and C001
	bothVersions := cs.ListVersions("D001", "C001")
	if len(bothVersions) != 1 {
		t.Errorf("Expected 1 version for D001+C001, got %d", len(bothVersions))
	}
}

func TestGetLatestVersion(t *testing.T) {
	cs := NewConfigStore()

	older := &CaliberVersion{
		VersionID:      "v1.0",
		CreatedAt:      time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		DepartmentCode: "D001",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
	}
	newer := &CaliberVersion{
		VersionID:      "v2.0",
		CreatedAt:      time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		DepartmentCode: "D001",
		DiseaseCode:    "C001",
		AST:            &dsl.CaliberAST{},
	}

	cs.RegisterVersion(older)
	cs.RegisterVersion(newer)

	latest, err := cs.GetLatestVersion("D001", "C001")
	if err != nil {
		t.Errorf("GetLatestVersion failed: %v", err)
	}
	if latest.VersionID != "v2.0" {
		t.Errorf("Expected latest version v2.0, got %s", latest.VersionID)
	}
}

func TestGetLatestVersion_NotFound(t *testing.T) {
	cs := NewConfigStore()

	_, err := cs.GetLatestVersion("D999", "C999")
	if err != ErrVersionNotFound {
		t.Errorf("Expected ErrVersionNotFound, got %v", err)
	}
}

func TestListAllVersions(t *testing.T) {
	cs := NewConfigStore()

	v1 := &CaliberVersion{VersionID: "v1.0", AST: &dsl.CaliberAST{}}
	v2 := &CaliberVersion{VersionID: "v2.0", AST: &dsl.CaliberAST{}}
	v3 := &CaliberVersion{VersionID: "v3.0", AST: &dsl.CaliberAST{}}

	cs.RegisterVersion(v1)
	cs.RegisterVersion(v2)
	cs.RegisterVersion(v3)

	all := cs.ListAllVersions()
	if len(all) != 3 {
		t.Errorf("Expected 3 versions, got %d", len(all))
	}
}