// Package config gère la lecture des fichiers de configuration JSON
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// LogConfig représente la configuration d'un fichier de log
type LogConfig struct {
	ID   string `json:"id"`   // Identifiant unique pour le log
	Path string `json:"path"` // Chemin vers le fichier de log
	Type string `json:"type"` // Type de log
}

// LoadConfig charge la configuration depuis un fichier JSON
// Retourne une slice de LogConfig ou une erreur si le fichier ne peut pas être lu
func LoadConfig(configPath string) ([]LogConfig, error) {
	// Vérifier si le fichier existe
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("fichier de configuration introuvable: %s", configPath)
	}

	// Lire le contenu du fichier
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la lecture du fichier de configuration: %w", err)
	}

	// Parser le JSON
	var configs []LogConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return nil, fmt.Errorf("erreur lors du parsing JSON: %w", err)
	}

	// Valider la configuration
	if err := validateConfigs(configs); err != nil {
		return nil, fmt.Errorf("configuration invalide: %w", err)
	}

	return configs, nil
}

// validateConfigs valide que les configurations sont correctes
func validateConfigs(configs []LogConfig) error {
	if len(configs) == 0 {
		return fmt.Errorf("aucune configuration trouvée")
	}

	// Vérifier les IDs uniques
	seen := make(map[string]bool)
	for _, config := range configs {
		if config.ID == "" {
			return fmt.Errorf("ID manquant pour un log")
		}
		if config.Path == "" {
			return fmt.Errorf("chemin manquant pour le log %s", config.ID)
		}
		if config.Type == "" {
			return fmt.Errorf("type manquant pour le log %s", config.ID)
		}

		if seen[config.ID] {
			return fmt.Errorf("ID dupliqué: %s", config.ID)
		}
		seen[config.ID] = true
	}

	return nil
}
