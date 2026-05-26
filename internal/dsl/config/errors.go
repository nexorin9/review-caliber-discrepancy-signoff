package config

import "errors"

var (
	// ErrInvalidVersionID indicates the version ID is empty or invalid
	ErrInvalidVersionID = errors.New("invalid version ID: cannot be empty")

	// ErrInvalidAST indicates the AST is nil
	ErrInvalidAST = errors.New("invalid AST: cannot be nil")

	// ErrVersionNotFound indicates the requested version does not exist
	ErrVersionNotFound = errors.New("version not found")

	// ErrNoCurrentVersion indicates no version has been set as current
	ErrNoCurrentVersion = errors.New("no current version set")
)