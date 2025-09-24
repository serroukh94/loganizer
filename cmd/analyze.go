package cmd

import (
	"fmt"
	"os"

	"github.com/axellelanca/go_loganizer/internal/analyzer"
	"github.com/axellelanca/go_loganizer/internal/config"
	"github.com/axellelanca/go_loganizer/internal/reporter"
	"github.com/spf13/cobra"
)

var (
	configPath   string
	outputPath   string
	statusFilter string
)

// analyzeCmd représente la commande analyze
var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyse des fichiers de logs spécifiés dans la configuration",
	Long: `La commande analyze traite plusieurs fichiers de logs en parallèle 
selon la configuration fournie dans un fichier JSON.

Fonctionnalités:
- Traitement concurrent avec goroutines et WaitGroups
- Gestion d'erreurs personnalisées (fichiers introuvables, erreurs de parsing)
- Collecte des résultats via channels sécurisés
- Export optionnel des résultats au format JSON
- Filtrage optionnel par statut (OK/FAILED)

Exemple d'utilisation:
  loganalyzer analyze -c config.json
  loganalyzer analyze -c config.json -o report.json
  loganalyzer analyze -c config.json -o report.json --status FAILED`,
	Run: runAnalyze,
}

func init() {
	rootCmd.AddCommand(analyzeCmd)

	// Drapeaux de la commande analyze
	analyzeCmd.Flags().StringVarP(&configPath, "config", "c", "",
		"Chemin vers le fichier de configuration JSON (requis)")
	analyzeCmd.Flags().StringVarP(&outputPath, "output", "o", "",
		"Chemin de sortie pour le rapport JSON (optionnel)")
	analyzeCmd.Flags().StringVar(&statusFilter, "status", "",
		"Filtrer les résultats par statut: OK ou FAILED (optionnel)")

	// Marquer le drapeau config comme requis
	analyzeCmd.MarkFlagRequired("config")
}

// runAnalyze exécute la commande d'analyse
func runAnalyze(cmd *cobra.Command, args []string) {
	fmt.Println("🚀 Démarrage de l'analyse des logs...")
	fmt.Printf("📋 Configuration: %s\n", configPath)

	if outputPath != "" {
		fmt.Printf("📄 Sortie JSON: %s\n", outputPath)
	}

	if statusFilter != "" {
		fmt.Printf("🔍 Filtre de statut: %s\n", statusFilter)
	}

	fmt.Println()

	// 1. Charger la configuration
	fmt.Println("📖 Chargement de la configuration...")
	configs, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erreur lors du chargement de la configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Configuration chargée: %d logs à analyser\n\n", len(configs))

	// 2. Créer l'analyseur et lancer l'analyse
	fmt.Println("🔍 Analyse en cours...")
	logAnalyzer := analyzer.NewLogAnalyzer(5) // Max 5 goroutines simultanées
	results := logAnalyzer.AnalyzeLogs(configs)

	// 3. Filtrer les résultats si nécessaire (BONUS 3)
	if statusFilter != "" {
		originalCount := len(results)
		results = reporter.FilterResults(results, statusFilter)
		fmt.Printf("🔍 Filtrage appliqué: %d/%d résultats correspondent au filtre '%s'\n\n",
			len(results), originalCount, statusFilter)
	}

	// 4. Afficher le résumé sur la console
	analyzer.PrintSummary(results)

	// 5. Exporter vers JSON si demandé
	if outputPath != "" {
		fmt.Println("📄 Export du rapport JSON...")
		jsonReporter := reporter.NewJSONReporter()

		if err := jsonReporter.ExportResults(results, outputPath); err != nil {
			fmt.Fprintf(os.Stderr, "❌ Erreur lors de l'export JSON: %v\n", err)
			os.Exit(1)
		}

		// Afficher un aperçu du JSON
		reporter.PrintJSONPreview(results)
	}

	fmt.Println("🎉 Analyse terminée avec succès!")
}
