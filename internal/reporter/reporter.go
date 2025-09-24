// Package reporter gère l'export des résultats d'analyse
package reporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/axellelanca/go_loganizer/internal/analyzer"
)

// JSONReporter gère l'export des résultats au format JSON
type JSONReporter struct{}

// NewJSONReporter crée un nouveau reporter JSON
func NewJSONReporter() *JSONReporter {
	return &JSONReporter{}
}

// ExportResults exporte les résultats d'analyse vers un fichier JSON
func (r *JSONReporter) ExportResults(results []analyzer.LogAnalysisResult, outputPath string) error {
	// Si aucun chemin spécifié, ne rien faire
	if outputPath == "" {
		return nil
	}

	// Créer les répertoires parents si nécessaire (BONUS 1)
	if err := r.createDirectoriesIfNeeded(outputPath); err != nil {
		return fmt.Errorf("impossible de créer les répertoires: %w", err)
	}

	// Ajouter un timestamp au nom du fichier si demandé (BONUS 2)
	finalPath := r.addTimestampIfNeeded(outputPath)

	// Marshaller les résultats en JSON avec indentation
	jsonData, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("erreur lors de la sérialisation JSON: %w", err)
	}

	// Écrire le fichier JSON
	if err := os.WriteFile(finalPath, jsonData, 0644); err != nil {
		return fmt.Errorf("erreur lors de l'écriture du fichier %s: %w", finalPath, err)
	}

	fmt.Printf("✅ Rapport exporté avec succès: %s\n", finalPath)
	return nil
}

// createDirectoriesIfNeeded crée les répertoires parents si nécessaire (BONUS 1)
func (r *JSONReporter) createDirectoriesIfNeeded(outputPath string) error {
	dir := filepath.Dir(outputPath)

	// Vérifier si le répertoire existe déjà
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		// Créer tous les répertoires parents
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("impossible de créer le répertoire %s: %w", dir, err)
		}
		fmt.Printf("📁 Répertoires créés: %s\n", dir)
	}

	return nil
}

// addTimestampIfNeeded ajoute un timestamp au nom du fichier (BONUS 2)
func (r *JSONReporter) addTimestampIfNeeded(outputPath string) string {
	// Pour ce TP, on va toujours ajouter le timestamp
	// Format: AAMMJJ_nom_original.json
	now := time.Now()
	timestamp := now.Format("060102") // Format AAMMJJ

	// Décomposer le chemin
	dir := filepath.Dir(outputPath)
	fileName := filepath.Base(outputPath)
	ext := filepath.Ext(fileName)
	nameWithoutExt := fileName[:len(fileName)-len(ext)]

	// Reconstruire le nom avec le timestamp
	newFileName := fmt.Sprintf("%s_%s%s", timestamp, nameWithoutExt, ext)
	return filepath.Join(dir, newFileName)
}

// FilterResults filtre les résultats par statut (BONUS 3)
func FilterResults(results []analyzer.LogAnalysisResult, statusFilter string) []analyzer.LogAnalysisResult {
	if statusFilter == "" {
		return results
	}

	var filtered []analyzer.LogAnalysisResult
	for _, result := range results {
		if result.Status == statusFilter {
			filtered = append(filtered, result)
		}
	}

	return filtered
}

// PrintJSONPreview affiche un aperçu des résultats JSON
func PrintJSONPreview(results []analyzer.LogAnalysisResult) {
	if len(results) == 0 {
		fmt.Println("Aucun résultat à afficher.")
		return
	}

	fmt.Printf("\n=== Aperçu du JSON (premiers résultats) ===\n")

	// Limiter l'aperçu aux 3 premiers résultats
	preview := results
	if len(results) > 3 {
		preview = results[:3]
	}

	jsonData, err := json.MarshalIndent(preview, "", "  ")
	if err != nil {
		fmt.Printf("Erreur lors de la génération de l'aperçu: %v\n", err)
		return
	}

	fmt.Println(string(jsonData))

	if len(results) > 3 {
		fmt.Printf("... et %d autres résultats\n", len(results)-3)
	}
	fmt.Println()
}
