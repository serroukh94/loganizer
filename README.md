# 🚀 GoLog Analyzer - Outil d'Analyse de Logs Distribuée

[![Go Version](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

GoLog Analyzer est un outil en ligne de commande (CLI) développé en Go pour analyser des fichiers de logs provenant de diverses sources de manière concurrentielle et robuste.

## 📋 Table des Matières

- [Fonctionnalités](#-fonctionnalités)
- [Installation](#-installation)
- [Utilisation](#-utilisation)
- [Architecture](#-architecture)
- [Exemples](#-exemples)
- [Documentation API](#-documentation-api)
- [Développement](#-développement)
- [Équipe](#-équipe)
- [Contribuer](#-contribuer)

## ✨ Fonctionnalités

### Fonctionnalités Principales
- 🔄 **Analyse Concurrente** : Traitement de multiples logs en parallèle avec goroutines
- ⚡ **Haute Performance** : Utilisation de WaitGroups et channels pour une efficacité maximale
- 🛡️ **Gestion d'Erreurs Robuste** : Erreurs personnalisées avec `errors.Is` et `errors.As`
- 📊 **Export JSON** : Génération de rapports détaillés au format JSON
- 🎯 **Interface CLI Intuitive** : Powered by Cobra avec drapeaux et sous-commandes
- 📁 **Architecture Modulaire** : Code organisé en packages logiques

### Fonctionnalités Bonus Implémentées
- 📂 **Création Automatique de Dossiers** : Création des répertoires de sortie si inexistants
- 🕒 **Horodatage Automatique** : Ajout de timestamps aux fichiers de rapport (format AAMMJJ)
- 🔍 **Filtrage par Statut** : Filtrage des résultats par statut (OK/FAILED)
- ➕ **Ajout de Logs** : Commande pour ajouter dynamiquement des configurations

## 🛠️ Installation

### Prérequis
- Go 1.24+ installé
- Git pour le clonage du repository

### Étapes d'Installation

```bash
# Cloner le repository
git clone https://github.com/axellelanca/loganizer.git
cd loganizer

# Installer les dépendances
go mod tidy

# Compiler l'application
go build -o loganalyzer .

# (Optionnel) Installer globalement
go install .
```

## 🚀 Utilisation

### Commandes Disponibles

#### Commande `analyze`
Analyse des fichiers de logs selon une configuration JSON.

```bash
# Analyse basique
./loganalyzer analyze -c config.json

# Analyse avec export JSON
./loganalyzer analyze -c config.json -o report.json

# Analyse avec filtrage par statut
./loganalyzer analyze -c config.json --status FAILED

# Combinaison d'options
./loganalyzer analyze -c config.json -o reports/analysis.json --status OK
```

**Options disponibles :**
- `-c, --config` : Chemin vers le fichier de configuration JSON (requis)
- `-o, --output` : Chemin de sortie pour le rapport JSON (optionnel)
- `--status` : Filtrer par statut (OK ou FAILED) (optionnel)

#### Commande `add-log` (BONUS)
Ajout dynamique de configurations de logs.

```bash
# Ajouter un nouveau log à la configuration
./loganalyzer add-log --id "new-server" --path "/var/log/new.log" --type "nginx" --file config.json
```

**Options disponibles :**
- `--id` : Identifiant unique du log (requis)
- `--path` : Chemin vers le fichier de log (requis)
- `--type` : Type de log (requis)
- `--file` : Fichier de configuration à modifier (requis)

### Format de Configuration

Le fichier de configuration JSON doit respecter le format suivant :

```json
[
  {
    "id": "web-server-1",
    "path": "logs/access.log",
    "type": "nginx-access"
  },
  {
    "id": "app-backend-2",
    "path": "logs/errors.log",
    "type": "custom-app"
  }
]
```

**Champs obligatoires :**
- `id` : Identifiant unique pour le log
- `path` : Chemin (absolu ou relatif) vers le fichier de log
- `type` : Type de log (informatif)

### Format de Rapport JSON

```json
[
  {
    "log_id": "web-server-1",
    "file_path": "logs/access.log",
    "status": "OK",
    "message": "Analyse terminée avec succès.",
    "error_details": "",
    "process_time": 127
  },
  {
    "log_id": "invalid-path",
    "file_path": "/non/existent/log.log",
    "status": "FAILED",
    "message": "Fichier introuvable.",
    "error_details": "fichier introuvable: /non/existent/log.log - Le fichier spécifié n'existe pas",
    "process_time": 2
  }
]
```

## 🏗️ Architecture

Le projet suit une architecture modulaire avec séparation claire des responsabilités :

```
loganizer/
├── cmd/                    # Commandes CLI (Cobra)
│   ├── root.go            # Commande racine
│   ├── analyze.go         # Commande d'analyse
│   └── add_log.go         # Commande d'ajout (BONUS)
├── internal/              # Packages internes
│   ├── config/            # Gestion des configurations JSON
│   │   └── config.go
│   ├── analyzer/          # Logique d'analyse et erreurs
│   │   ├── analyzer.go
│   │   └── errors.go
│   └── reporter/          # Export et rapports JSON
│       └── reporter.go
├── test_logs/             # Fichiers de test
├── config.json            # Configuration par défaut
├── go.mod                 # Dépendances Go
├── main.go                # Point d'entrée
└── README.md              # Documentation
```

### Packages Internes

#### `internal/config`
- Lecture et validation des fichiers de configuration JSON
- Validation de l'unicité des IDs et de la présence des champs requis

#### `internal/analyzer`
- **Erreurs personnalisées** :
  - `FileNotFoundError` : Fichiers introuvables/inaccessibles
  - `ParseError` : Erreurs de traitement/parsing
- **Analyse concurrentielle** avec goroutines, WaitGroups et channels
- Limitation de la concurrence avec sémaphores
- Simulation d'analyse avec délais aléatoires (50-200ms)

#### `internal/reporter`
- Export des résultats au format JSON avec indentation
- Création automatique des répertoires de sortie (BONUS)
- Horodatage automatique des fichiers (BONUS)
- Filtrage des résultats par statut (BONUS)

## 📖 Exemples

### Exemple Complet d'Utilisation

```bash
# 1. Créer une configuration
cat > my_config.json << EOF
[
  {
    "id": "web-access",
    "path": "test_logs/access.log",
    "type": "nginx"
  },
  {
    "id": "app-errors",
    "path": "test_logs/errors.log",
    "type": "application"
  }
]
EOF

# 2. Analyser les logs
./loganalyzer analyze -c my_config.json

# 3. Exporter avec filtrage
./loganalyzer analyze -c my_config.json -o reports/failed_logs.json --status FAILED

# 4. Ajouter un nouveau log
./loganalyzer add-log --id "db-log" --path "/var/log/mysql.log" --type "mysql" --file my_config.json
```

### Sortie Console Exemple

```
🚀 Démarrage de l'analyse des logs...
📋 Configuration: config.json
📄 Sortie JSON: report.json

📖 Chargement de la configuration...
✅ Configuration chargée: 6 logs à analyser

🔍 Analyse en cours...

=== Résumé de l'Analyse des Logs ===

✅ [web-server-1] test_logs/access.log
   Statut: OK | Message: Analyse terminée avec succès. | Temps: 127ms

❌ [invalid-path] /non/existent/log.log
   Statut: FAILED | Message: Fichier introuvable. | Temps: 2ms
   Erreur: fichier introuvable: /non/existent/log.log - Le fichier spécifié n'existe pas

=== Statistiques ===
Total: 6 logs | Succès: 4 | Échecs: 2

📄 Export du rapport JSON...
📁 Répertoires créés: reports/2024
✅ Rapport exporté avec succès: reports/2024/240924_report.json

🎉 Analyse terminée avec succès!
```

## 📚 Documentation API

### Types Principaux

#### `config.LogConfig`
```go
type LogConfig struct {
    ID   string `json:"id"`   // Identifiant unique
    Path string `json:"path"` // Chemin du fichier
    Type string `json:"type"` // Type de log
}
```

#### `analyzer.LogAnalysisResult`
```go
type LogAnalysisResult struct {
    LogID        string `json:"log_id"`
    FilePath     string `json:"file_path"`
    Status       string `json:"status"`        // "OK" ou "FAILED"
    Message      string `json:"message"`
    ErrorDetails string `json:"error_details"`
    ProcessTime  int    `json:"process_time"`  // En millisecondes
}
```

#### Erreurs Personnalisées

```go
// Fichier introuvable
type FileNotFoundError struct {
    Path    string
    Message string
}

// Erreur de parsing
type ParseError struct {
    Path    string
    Message string
    Cause   error
}
```

## 🔧 Développement

### Structure du Code

Le code suit les bonnes pratiques Go avec :
- **Séparation des responsabilités** : Chaque package a un rôle précis
- **Gestion d'erreurs robuste** : Utilisation d'erreurs typées et wrapping
- **Concurrence sûre** : Utilisation de patterns Go idiomatiques
- **Documentation** : Commentaires pour toutes les fonctions publiques

### Concepts Techniques Implémentés

1. **Concurrence** :
   - Goroutines pour le traitement parallèle
   - WaitGroups pour la synchronisation
   - Channels pour la collecte de résultats
   - Sémaphores pour limiter la concurrence

2. **Gestion d'erreurs** :
   - Erreurs personnalisées avec interface `error`
   - `errors.Is()` et `errors.As()` pour le type checking
   - Error wrapping avec `fmt.Errorf()` et `%w`

3. **Architecture CLI** :
   - Cobra pour les commandes et drapeaux
   - Validation des paramètres
   - Interface utilisateur intuitive

## 👥 Équipe

### Développeurs Principaux
- **[Votre Nom]** - Développeur Principal
  - Architecture du projet
  - Implémentation de la concurrence (goroutines, channels)
  - Gestion des erreurs personnalisées

### Contributions
- **Package Config** : Lecture et validation JSON
- **Package Analyzer** : Logique d'analyse concurrentielle
- **Package Reporter** : Export JSON et fonctionnalités bonus
- **Interface CLI** : Commandes Cobra et UX

## 🤝 Contribuer

Les contributions sont les bienvenues ! Veuillez suivre ces étapes :

1. **Fork** le projet
2. Créer une **branche feature** (`git checkout -b feature/AmazingFeature`)
3. **Commit** vos changements (`git commit -m 'Add AmazingFeature'`)
4. **Push** sur la branche (`git push origin feature/AmazingFeature`)
5. Ouvrir une **Pull Request**

### Standards de Code
- Utiliser `gofmt` pour le formatage
- Ajouter des commentaires pour les fonctions publiques
- Suivre les conventions Go standard
- Écrire des tests pour les nouvelles fonctionnalités

## 📄 Licence

Ce projet est sous licence MIT. Voir le fichier [LICENSE](LICENSE) pour plus de détails.

## 🔗 Liens Utiles

- [Documentation Go](https://golang.org/doc/)
- [Cobra CLI](https://github.com/spf13/cobra)
- [Go Modules](https://blog.golang.org/using-go-modules)

---

**Note** : Ce projet a été développé dans le cadre d'un TP académique sur la programmation concurrente en Go et les interfaces CLI.