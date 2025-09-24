package analyzer

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/axellelanca/go_loganizer/internal/config"
)

// LogAnalysisResult représente le résultat de l'analyse d'un log
type LogAnalysisResult struct {
	LogID        string `json:"log_id"`        // ID du log analysé
	FilePath     string `json:"file_path"`     // Chemin du fichier analysé
	Status       string `json:"status"`        // Statut: "OK" ou "FAILED"
	Message      string `json:"message"`       // Message de résultat
	ErrorDetails string `json:"error_details"` // Détails d'erreur si applicable
	ProcessTime  int    `json:"process_time"`  // Temps de traitement en ms
}

// LogAnalyzer gère l'analyse concurrentielle des logs
type LogAnalyzer struct {
	maxConcurrency int // Nombre maximum de goroutines simultanées
}

// NewLogAnalyzer crée un nouvel analyseur de logs
func NewLogAnalyzer(maxConcurrency int) *LogAnalyzer {
	if maxConcurrency <= 0 {
		maxConcurrency = 10 // Valeur par défaut
	}
	return &LogAnalyzer{
		maxConcurrency: maxConcurrency,
	}
}

// AnalyzeLogs analyse une liste de configurations de logs en parallèle
func (la *LogAnalyzer) AnalyzeLogs(configs []config.LogConfig) []LogAnalysisResult {
	// Canal pour collecter les résultats
	resultChan := make(chan LogAnalysisResult, len(configs))

	// WaitGroup pour attendre toutes les goroutines
	var wg sync.WaitGroup

	// Canal pour limiter la concurrence
	semaphore := make(chan struct{}, la.maxConcurrency)

	// Lancer une goroutine pour chaque configuration
	for _, cfg := range configs {
		wg.Add(1)
		go func(logConfig config.LogConfig) {
			defer wg.Done()

			// Acquérir le sémaphore pour limiter la concurrence
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Analyser le log
			result := la.analyzeLog(logConfig)

			// Envoyer le résultat dans le canal
			resultChan <- result
		}(cfg)
	}

	// Goroutine pour fermer le canal une fois toutes les analyses terminées
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collecter tous les résultats
	var results []LogAnalysisResult
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

// analyzeLog analyse un seul fichier de log
func (la *LogAnalyzer) analyzeLog(cfg config.LogConfig) LogAnalysisResult {
	startTime := time.Now()

	// Vérifier si le fichier existe et est accessible
	fileInfo, err := os.Stat(cfg.Path)
	if err != nil {
		if os.IsNotExist(err) {
			// Fichier introuvable
			fileErr := NewFileNotFoundError(cfg.Path, "Le fichier spécifié n'existe pas")
			return LogAnalysisResult{
				LogID:        cfg.ID,
				FilePath:     cfg.Path,
				Status:       "FAILED",
				Message:      "Fichier introuvable.",
				ErrorDetails: fileErr.Error(),
				ProcessTime:  int(time.Since(startTime).Milliseconds()),
			}
		} else {
			// Autre erreur d'accès au fichier
			fileErr := NewFileNotFoundError(cfg.Path, fmt.Sprintf("Impossible d'accéder au fichier: %v", err))
			return LogAnalysisResult{
				LogID:        cfg.ID,
				FilePath:     cfg.Path,
				Status:       "FAILED",
				Message:      "Erreur d'accès au fichier.",
				ErrorDetails: fileErr.Error(),
				ProcessTime:  int(time.Since(startTime).Milliseconds()),
			}
		}
	}

	// Vérifier si c'est un fichier régulier
	if !fileInfo.Mode().IsRegular() {
		parseErr := NewParseError(cfg.Path, "Le chemin ne pointe pas vers un fichier régulier", nil)
		return LogAnalysisResult{
			LogID:        cfg.ID,
			FilePath:     cfg.Path,
			Status:       "FAILED",
			Message:      "Le chemin n'est pas un fichier valide.",
			ErrorDetails: parseErr.Error(),
			ProcessTime:  int(time.Since(startTime).Milliseconds()),
		}
	}

	// Simuler l'analyse avec un délai aléatoire (50 à 200 ms)
	sleepTime := time.Duration(rand.Intn(151)+50) * time.Millisecond
	time.Sleep(sleepTime)

	// Simuler différents scénarios selon la taille du fichier
	if fileInfo.Size() == 0 {
		// Fichier vide
		return LogAnalysisResult{
			LogID:        cfg.ID,
			FilePath:     cfg.Path,
			Status:       "OK",
			Message:      "Fichier analysé avec succès (fichier vide).",
			ErrorDetails: "",
			ProcessTime:  int(time.Since(startTime).Milliseconds()),
		}
	}

	// Simuler une erreur de parsing pour les fichiers "corrompus" (basé sur le nom)
	if cfg.ID == "corrupted-log" {
		parseErr := NewParseError(cfg.Path, "Format de log non reconnu ou corrompu", nil)
		return LogAnalysisResult{
			LogID:        cfg.ID,
			FilePath:     cfg.Path,
			Status:       "FAILED",
			Message:      "Erreur lors du parsing du fichier.",
			ErrorDetails: parseErr.Error(),
			ProcessTime:  int(time.Since(startTime).Milliseconds()),
		}
	}

	// Succès par défaut
	return LogAnalysisResult{
		LogID:        cfg.ID,
		FilePath:     cfg.Path,
		Status:       "OK",
		Message:      "Analyse terminée avec succès.",
		ErrorDetails: "",
		ProcessTime:  int(time.Since(startTime).Milliseconds()),
	}
}

// PrintSummary affiche un résumé des résultats sur la console
func PrintSummary(results []LogAnalysisResult) {
	fmt.Printf("\n=== Résumé de l'Analyse des Logs ===\n\n")

	successCount := 0
	failureCount := 0

	for _, result := range results {
		status := "✅"
		if result.Status == "FAILED" {
			status = "❌"
			failureCount++
		} else {
			successCount++
		}

		fmt.Printf("%s [%s] %s\n", status, result.LogID, result.FilePath)
		fmt.Printf("   Statut: %s | Message: %s | Temps: %dms\n",
			result.Status, result.Message, result.ProcessTime)

		if result.ErrorDetails != "" {
			fmt.Printf("   Erreur: %s\n", result.ErrorDetails)
		}
		fmt.Println()
	}

	fmt.Printf("=== Statistiques ===\n")
	fmt.Printf("Total: %d logs | Succès: %d | Échecs: %d\n",
		len(results), successCount, failureCount)
	fmt.Println()
}
