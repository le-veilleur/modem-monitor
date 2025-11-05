# 📡 Moniteur de signal modem USB

Un projet complet de monitoring de la qualité du signal d'un modem 4G/LTE USB en temps réel, développé en Go.

## 📋 Description

Ce projet permet de monitorer en temps réel la qualité du signal d'un modem USB 4G/LTE en utilisant les commandes AT. Il affiche le signal, génère des alertes en cas de signal faible, et sauvegarde l'historique des mesures.

## ✨ Fonctionnalités

- ✅ **Connexion série** au modem USB via port série (`/dev/ttyUSB0`)
- ✅ **Communication AT** avec le modem (commandes AT+CSQ)
- ✅ **Parsing des réponses** pour extraire la valeur du signal
- ✅ **Monitoring continu** en temps réel (toutes les 5 secondes)
- ✅ **Alertes automatiques** si signal faible (< 10, < 5)
- ✅ **Historique des mesures** sauvegardé dans `logs/`
- ✅ **Mode test/simulation** pour tester sans modem

## 🏗️ Architecture

```
modem-monitor/
├── connection/          # Connexion série USB au modem
│   └── serial.go       # Ouvrir/fermer le port série
├── communication/       # Envoi/réception de commandes AT
│   └── command.go      # Envoyer commandes AT et lire réponses
├── parser/             # Parsing des réponses du modem
│   └── signal.go       # Extraire la valeur du signal
├── monitor/            # Logique métier de monitoring
│   └── signal.go       # Monitoring continu, alertes, historique
├── logs/               # Historique des mesures (créé automatiquement)
├── main.go             # Point d'entrée du programme
└── README.md           # Ce fichier
```

## 🚀 Installation

### Prérequis

- Go 1.24.1 ou supérieur
- Linux (testé sur WSL2, Ubuntu, Raspberry Pi)
- Modem USB 4G/LTE compatible AT (ou mode test)

### Installation des dépendances

```bash
go mod download
```

## 📖 Utilisation

### Mode test (sans modem)

Pour tester le projet sans modem physique :

```bash
go run main.go --test
```

### Mode réel (avec modem USB)

1. **Brancher le modem USB** (ex: Huawei E3372, ZTE MF823)

2. **Vérifier que le modem est détecté** :
   ```bash
   ls -l /dev/ttyUSB*
   ```

3. **Configurer les permissions** (si nécessaire) :
   ```bash
   sudo usermod -a -G dialout $USER
   # Puis se déconnecter/reconnecter
   ```

4. **Exécuter le programme** :
   ```bash
   go run main.go
   ```

   Ou avec sudo (temporaire) :
   ```bash
   sudo go run main.go
   ```

### Compilation

```bash
go build -o modem-monitor
./modem-monitor
```

## 📊 Exemple de sortie

```
=== MODE TEST/SIMULATION ===
Démarrage du monitoring TEST (intervalle: 5s)...
[MODE TEST] Signal simulé: 25
Signal: 25 (81%)
[MODE TEST] Signal simulé: 8
Signal: 8 (26%)
⚠️  ALERTE: Signal faible (< 10) !
[MODE TEST] Signal simulé: 3
Signal: 3 (10%)
⚠️  ALERTE CRITIQUE: Signal très faible (< 5) !
```

## 📁 Fichiers d'historique

Les mesures sont sauvegardées automatiquement dans :
```
logs/history-YYYY-MM-DD.log
```

Format :
```
2024-01-15 10:30:00 - Signal: 25 (81%)
2024-01-15 10:30:05 - Signal: 24 (77%)
2024-01-15 10:30:10 - Signal: 23 (74%)
```

## 🔧 Configuration

### Changer le port série

Modifier dans `main.go` :
```go
port, err := openModemConnection("/dev/ttyUSB1")  // Au lieu de ttyUSB0
```

### Changer l'intervalle de monitoring

Modifier dans `main.go` :
```go
err = monitor.StartMonitoring(port, 10*time.Second)  // Au lieu de 5s
```

### Seuils d'alerte

Modifier dans `monitor/signal.go` :
```go
func checkSignalAlert(signal int) string {
    switch {
    case signal < 5:   // Modifier le seuil critique
    case signal < 10:  // Modifier le seuil faible
    case signal < 15:  // Modifier le seuil moyen
    }
}
```

## 🧪 Test

Le projet inclut un mode test/simulation qui génère des valeurs de signal aléatoires :

```bash
go run main.go --test
```

## 📚 Documentation

Pour comprendre le projet en profondeur, voir :
- `COURS.md` - Cours complet sur le projet et le développement logiciel (systèmes)

## 🛠️ Développement

### Structure du code

- **connection/** : Gestion de la connexion série (première pierre)
- **communication/** : Communication avec le modem (commandes AT)
- **parser/** : Parsing des réponses (extraction des données)
- **monitor/** : Logique métier (monitoring, alertes, historique)

### Philosophie de développement

Ce projet suit la méthodologie **"première pierre"** pour le développement logiciel (systèmes) :
1. **Connexion à l'équipement** (infrastructure)
2. **Communication basique** (protocole)
3. **Parsing de réponses** (extraction)
4. **Logique métier** (orchestration)
5. **Monitoring et alertes** (surveillance)

## 🐛 Résolution de problèmes

### Erreur : "permission denied"

**Solution** :
```bash
sudo usermod -a -G dialout $USER
# Puis se déconnecter/reconnecter
```

### Erreur : "no such file or directory"

Le modem n'est pas branché ou n'est pas détecté.

**Solution** :
```bash
# Vérifier si le modem est branché
ls -l /dev/ttyUSB*

# Si rien n'apparaît, le modem n'est pas détecté
```

### Erreur : "timeout" ou "no response"

Le modem ne répond pas aux commandes AT.

**Solution** :
- Vérifier que le modem supporte les commandes AT
- Essayer avec un autre modem USB
- Utiliser le mode test pour tester le code

## 📝 Licence

Ce projet est un projet éducatif et d'apprentissage.

## 🤝 Contribution

Ce projet est conçu pour l'apprentissage du développement logiciel (systèmes). N'hésitez pas à le modifier et l'améliorer !

## 📖 Références

- [Commandes AT](https://en.wikipedia.org/wiki/Hayes_command_set)
- [Ports série Linux](https://en.wikipedia.org/wiki/Serial_port)
- [Go Documentation](https://golang.org/doc/)

---

**Fait avec ❤️ pour apprendre le développement logiciel (systèmes)**
