// Package cmd contient les commandes CLI de l'application
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd représente la commande racine
var rootCmd = &cobra.Command{
	Use:   "loganalyzer",
	Short: "GoLog Analyzer - Outil d'analyse de logs distribuée",
	Long: `GoLog Analyzer est un outil en ligne de commande développé en Go 
pour analyser des fichiers de logs provenant de diverses sources.

L'outil permet de:
- Analyser plusieurs logs en parallèle grâce aux goroutines
- Gérer les erreurs de manière robuste avec des erreurs personnalisées
- Exporter les résultats au format JSON
- Fournir des statistiques détaillées sur l'analyse

Utilisez 'loganalyzer analyze --help' pour voir les options de la commande d'analyse.`,
	Version: "1.0.0",
}

// Execute démarre l'exécution de la commande racine
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur lors de l'exécution de la commande: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Configuration globale de la commande racine
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
