package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/axellelanca/go_loganizer/internal/config"
	"github.com/spf13/cobra"
)

var (
	addLogID     string
	addLogPath   string
	addLogType   string
	addLogConfig string
)

// addLogCmd représente la commande add-log (BONUS)
var addLogCmd = &cobra.Command{
	Use:   "add-log",
	Short: "Ajouter une nouvelle configuration de log au fichier de configuration existant",
	Long: `La commande add-log permet d'ajouter manuellement une nouvelle configuration 
de log à un fichier de configuration JSON existant.

Cette commande est utile pour étendre dynamiquement la liste des logs à analyser 
sans avoir à éditer manuellement le fichier JSON.

Exemple d'utilisation:
  loganalyzer add-log --id new-server --path /var/log/new.log --type nginx-access --file config.json`,
	Run: runAddLog,
}

func init() {
	rootCmd.AddCommand(addLogCmd)

	// Drapeaux de la commande add-log
	addLogCmd.Flags().StringVar(&addLogID, "id", "",
		"Identifiant unique pour le nouveau log (requis)")
	addLogCmd.Flags().StringVar(&addLogPath, "path", "",
		"Chemin vers le fichier de log (requis)")
	addLogCmd.Flags().StringVar(&addLogType, "type", "",
		"Type du log (requis)")
	addLogCmd.Flags().StringVar(&addLogConfig, "file", "",
		"Chemin vers le fichier de configuration JSON (requis)")

	// Marquer tous les drapeaux comme requis
	addLogCmd.MarkFlagRequired("id")
	addLogCmd.MarkFlagRequired("path")
	addLogCmd.MarkFlagRequired("type")
	addLogCmd.MarkFlagRequired("file")
}

// runAddLog exécute la commande d'ajout de log
func runAddLog(cmd *cobra.Command, args []string) {
	fmt.Println("➕ Ajout d'une nouvelle configuration de log...")
	fmt.Printf("📋 Fichier de configuration: %s\n", addLogConfig)
	fmt.Printf("🆔 ID: %s\n", addLogID)
	fmt.Printf("📁 Chemin: %s\n", addLogPath)
	fmt.Printf("🏷️  Type: %s\n", addLogType)
	fmt.Println()

	// 1. Charger la configuration existante
	fmt.Println("📖 Chargement de la configuration existante...")
	configs, err := config.LoadConfig(addLogConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erreur lors du chargement de la configuration: %v\n", err)
		os.Exit(1)
	}

	// 2. Vérifier que l'ID n'existe pas déjà
	for _, cfg := range configs {
		if cfg.ID == addLogID {
			fmt.Fprintf(os.Stderr, "❌ Erreur: L'ID '%s' existe déjà dans la configuration\n", addLogID)
			os.Exit(1)
		}
	}

	// 3. Créer la nouvelle configuration
	newConfig := config.LogConfig{
		ID:   addLogID,
		Path: addLogPath,
		Type: addLogType,
	}

	// 4. Ajouter la nouvelle configuration à la liste
	configs = append(configs, newConfig)

	// 5. Sauvegarder le fichier mis à jour
	fmt.Println("💾 Sauvegarde de la configuration mise à jour...")

	jsonData, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erreur lors de la sérialisation JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(addLogConfig, jsonData, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erreur lors de l'écriture du fichier: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Configuration ajoutée avec succès!\n")
	fmt.Printf("📊 Total: %d configurations de logs\n", len(configs))
	fmt.Println("🎉 Fichier de configuration mis à jour!")
}
