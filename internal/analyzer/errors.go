// Package analyzer gère l'analyse des logs et les erreurs personnalisées
package analyzer

import (
	"errors"
	"fmt"
)

// Erreurs personnalisées pour l'analyse des logs

// FileNotFoundError représente une erreur de fichier introuvable
type FileNotFoundError struct {
	Path    string // Chemin du fichier
	Message string // Message d'erreur détaillé
}

func (e FileNotFoundError) Error() string {
	return fmt.Sprintf("fichier introuvable: %s - %s", e.Path, e.Message)
}

// ParseError représente une erreur de parsing/traitement
type ParseError struct {
	Path    string // Chemin du fichier
	Message string // Message d'erreur détaillé
	Cause   error  // Erreur sous-jacente
}

func (e ParseError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("erreur de parsing sur %s: %s (cause: %v)", e.Path, e.Message, e.Cause)
	}
	return fmt.Sprintf("erreur de parsing sur %s: %s", e.Path, e.Message)
}

func (e ParseError) Unwrap() error {
	return e.Cause
}

// NewFileNotFoundError crée une nouvelle erreur de fichier introuvable
func NewFileNotFoundError(path string, message string) FileNotFoundError {
	return FileNotFoundError{
		Path:    path,
		Message: message,
	}
}

// NewParseError crée une nouvelle erreur de parsing
func NewParseError(path string, message string, cause error) ParseError {
	return ParseError{
		Path:    path,
		Message: message,
		Cause:   cause,
	}
}

// IsFileNotFoundError vérifie si une erreur est de type FileNotFoundError
func IsFileNotFoundError(err error) bool {
	var fileErr FileNotFoundError
	return errors.As(err, &fileErr)
}

// IsParseError vérifie si une erreur est de type ParseError
func IsParseError(err error) bool {
	var parseErr ParseError
	return errors.As(err, &parseErr)
}

// GetFileNotFoundError extrait les détails d'une FileNotFoundError
func GetFileNotFoundError(err error) (FileNotFoundError, bool) {
	var fileErr FileNotFoundError
	if errors.As(err, &fileErr) {
		return fileErr, true
	}
	return FileNotFoundError{}, false
}

// GetParseError extrait les détails d'une ParseError
func GetParseError(err error) (ParseError, bool) {
	var parseErr ParseError
	if errors.As(err, &parseErr) {
		return parseErr, true
	}
	return ParseError{}, false
}
