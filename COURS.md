# 📚 Cours complet : Moniteur de signal modem USB

## 🎯 Introduction

Ce cours explique en détail le projet **Moniteur de signal modem USB** et les concepts fondamentaux du **développement logiciel (systèmes)**.

---

## 📖 Table des matières

1. [Introduction au développement logiciel (systèmes)](#1-introduction-au-développement-logiciel-systèmes)
2. [Architecture du projet](#2-architecture-du-projet)
3. [Étape 1 : Connexion série](#3-étape-1-connexion-série)
4. [Étape 2 : Communication basique](#4-étape-2-communication-basique)
5. [Étape 3 : Parsing de réponses](#5-étape-3-parsing-de-réponses)
6. [Étape 4 : Logique métier](#6-étape-4-logique-métier)
7. [Étape 5 : Alertes et historique](#7-étape-5-alertes-et-historique)
8. [Philosophie de développement](#8-philosophie-de-développement)
9. [Concepts clés](#9-concepts-clés)

---

## 1. Introduction au développement logiciel (systèmes)

### 🆚 Web vs Systèmes : La différence fondamentale

#### Développement Web

**Démarrage :**
```
1. Créer une API REST
   GET /api/users
   POST /api/users

2. Créer un serveur web
   npm start
   python app.py

3. Tester dans le navigateur
   http://localhost:3000
```

**Philosophie :** On commence par l'**interface** (API, serveur web)

#### Développement Logiciel (Systèmes)

**Démarrage :**
```
1. Connexion à l'équipement
   Modem USB → /dev/ttyUSB0
   Carte réseau → eth0
   Serveur TCP → 192.168.1.100:8080

2. Test de communication basique
   "AT" → Test de connexion
   "PING" → Test réseau
   "HELLO" → Test de communication

3. Parsing de réponse
   "+CSQ: 25" → Extraire le signal
   "OK" → Confirmer la commande
   "ERROR" → Gérer les erreurs
```

**Philosophie :** On commence par l'**infrastructure** (connexion, communication)

### 🎯 Pourquoi cette différence ?

- **Web** : L'utilisateur est l'interface (navigateur)
- **Systèmes** : L'équipement est l'interface (modem, routeur, capteur)

Sans connexion à l'équipement, pas de test possible.

---

## 2. Architecture du projet

### 📁 Structure des dossiers

```
modem-monitor/
├── connection/          # Connexion série (Étape 1)
│   └── serial.go
├── communication/       # Communication AT (Étape 2)
│   └── command.go
├── parser/             # Parsing réponses (Étape 3)
│   └── signal.go
├── monitor/            # Logique métier (Étape 4)
│   └── signal.go
├── logs/               # Historique (Étape 5)
└── main.go            # Point d'entrée
```

### 🔄 Flux de données

```
main.go
  ↓
connection/OpenSerialPort()  → Ouvre /dev/ttyUSB0
  ↓
communication/SendAndReadCommand()  → Envoie "AT+CSQ"
  ↓
communication/ReadResponse()  → Lit "+CSQ: 25,99\nOK\n"
  ↓
parser/ParseCSQ()  → Extrait 25
  ↓
monitor/StartMonitoring()  → Boucle de monitoring
  ↓
monitor/checkSignalAlert()  → Vérifie alertes
  ↓
monitor/saveToHistory()  → Sauvegarde dans logs/
```

---

## 3. Étape 1 : Connexion série

### 🎯 Objectif

**Ouvrir une connexion série au modem USB.**

### 💡 Pourquoi commencer ici ?

C'est la **première pierre** : sans connexion, rien ne fonctionne.

### 🔍 Concepts clés

#### 1. "Tout est un fichier" sous Linux

**Concept Unix/Linux :**

Sous Linux, tout est représenté comme un fichier :
- Fichiers normaux : `/home/user/document.txt`
- Répertoires : `/home/user/`
- **Périphériques** : `/dev/ttyUSB0` (modem USB) ← **Notre cas**
- Disques : `/dev/sda1`
- Processus : `/proc/1234/`

**Pourquoi ça marche ?**

Linux utilise la même interface de fichiers pour tout :
- Ouvrir : `os.OpenFile()`
- Lire : `file.Read()`
- Écrire : `file.Write()`
- Fermer : `file.Close()`

#### 2. Les périphériques dans `/dev/`

Quand tu branches un modem USB :
1. Linux le détecte
2. Crée un fichier dans `/dev/` (ex: `/dev/ttyUSB0`)
3. Ce fichier **représente** le modem
4. Tu peux lire/écrire dessus comme un fichier normal

#### 3. Les flags `os.OpenFile()`

```go
os.OpenFile("/dev/ttyUSB0", os.O_RDWR|os.O_NOCTTY, 0666)
```

- `os.O_RDWR` : Lecture + Écriture (on a besoin des deux)
- `os.O_NOCTTY` : Empêche le port de prendre le contrôle du terminal
- `0666` : Permissions (lecture/écriture pour tous)

### 📝 Code implémenté

```go
// connection/serial.go

func OpenSerialPort(port string) (*os.File, error) {
    serialPort, err := os.OpenFile(port, 
        os.O_RDWR|os.O_CREATE|unix.O_NOCTTY, 0666)
    if err != nil {
        return nil, err
    }
    return serialPort, nil
}
```

**Pourquoi `os.OpenFile()` ?**

Parce que `/dev/ttyUSB0` est un fichier (périphérique) sous Linux, on utilise la même fonction que pour ouvrir un fichier normal.

### ✅ Ce qu'on apprend

- **Connexion série** : Comment ouvrir un périphérique sous Linux
- **"Tout est un fichier"** : Concept fondamental Unix/Linux
- **Gestion d'erreurs** : Gérer les erreurs de connexion

---

## 4. Étape 2 : Communication basique

### 🎯 Objectif

**Envoyer une commande AT au modem et lire la réponse.**

### 💡 Pourquoi cette étape ?

Sans communication, on ne peut pas interagir avec le modem.

### 🔍 Concepts clés

#### 1. Les commandes AT

**AT = "Attention"**

C'est le préfixe de toutes les commandes pour les modems :
- `AT` → Test de connexion (réponse : `OK`)
- `AT+CSQ` → Demander la qualité du signal (réponse : `+CSQ: 25,99`)
- `AT+CGMI` → Demander le fabricant (réponse : `+CGMI: Huawei`)

**Format :**
- Commande : `AT\n` (AT suivi d'un saut de ligne)
- Réponse : `OK\n` ou `ERROR\n`

#### 2. Communication bidirectionnelle

```
1. Écrire sur le port série
   port.Write([]byte("AT+CSQ\n"))

2. Attendre que le modem traite
   time.Sleep(100 * time.Millisecond)

3. Lire la réponse
   port.Read(buffer)
```

#### 3. Buffer et timeout

**Buffer :**
- Tableau d'octets pour stocker la réponse
- Exemple : `buffer := make([]byte, 1024)`

**Timeout :**
- Attendre un peu après l'envoi
- Le modem peut prendre du temps à répondre
- Exemple : `time.Sleep(100 * time.Millisecond)`

### 📝 Code implémenté

```go
// communication/command.go

func SendCommand(serialPort *os.File, command string) error {
    commandWithNewline := command + "\n"  // Ajouter \n
    _, err := serialPort.Write([]byte(commandWithNewline))
    return err
}

func ReadResponse(serialPort *os.File) (string, error) {
    buffer := make([]byte, 1024)
    n, err := serialPort.Read(buffer)
    return string(buffer[:n]), err
}

func SendAndReadCommand(serialPort *os.File, command string) (string, error) {
    SendCommand(serialPort, command)
    time.Sleep(100 * time.Millisecond)  // Attendre
    return ReadResponse(serialPort)
}
```

**Pourquoi ajouter `\n` automatiquement ?**

Les commandes AT nécessitent toujours un retour à la ligne. En l'ajoutant automatiquement, on évite les erreurs.

**Pourquoi `Read()` au lieu de `ReadAll()` ?**

`ReadAll()` peut bloquer indéfiniment sur un port série. `Read()` avec un buffer de taille fixe est plus sûr.

### ✅ Ce qu'on apprend

- **Communication série** : Envoyer/recevoir des données
- **Commandes AT** : Protocole de communication avec les modems
- **Gestion des timeouts** : Attendre que l'équipement réponde

---

## 5. Étape 3 : Parsing de réponses

### 🎯 Objectif

**Extraire la valeur du signal depuis la réponse brute du modem.**

### 💡 Pourquoi cette étape ?

Les réponses du modem sont des strings brutes. Il faut les parser pour extraire les données utiles.

### 🔍 Concepts clés

#### 1. Le parsing

**Parsing = Analyser une chaîne de caractères pour en extraire des informations.**

**Exemple :**
- Réponse brute : `"+CSQ: 25,99\nOK\n"`
- Données extraites : Signal = `25`, BER = `99`

#### 2. Manipulation de strings en Go

**Fonctions utiles :**
- `strings.TrimSpace()` : Enlever espaces et `\n`
- `strings.Split()` : Diviser une string
- `strings.Contains()` : Vérifier si contient
- `strconv.Atoi()` : Convertir string → int

#### 3. Format des réponses AT

**Réponse simple :**
```
AT
OK
```

**Réponse avec données :**
```
AT+CSQ
+CSQ: 25,99
OK
```

**Réponse d'erreur :**
```
AT+INVALID
ERROR
```

### 📝 Code implémenté

```go
// parser/signal.go

func ParseCSQ(response string) (int, error) {
    // 1. Nettoyer la réponse
    response = strings.TrimSpace(response)
    
    // 2. Trouver la ligne "+CSQ:"
    lines := strings.Split(response, "\n")
    for _, line := range lines {
        if strings.Contains(line, "+CSQ:") {
            // 3. Extraire la valeur
            parts := strings.Split(line, ":")
            valueStr := strings.TrimSpace(parts[1])
            signalStr := strings.Split(valueStr, ",")[0]
            
            // 4. Convertir string → int
            signal, err := strconv.Atoi(signalStr)
            return signal, err
        }
    }
    return 0, errors.New("+CSQ: not found")
}
```

**Pourquoi parser ligne par ligne ?**

Les réponses peuvent contenir plusieurs lignes. Il faut trouver la ligne qui contient `+CSQ:`.

**Pourquoi `strconv.Atoi()` ?**

Pour convertir la string `"25"` en int `25`.

### ✅ Ce qu'on apprend

- **Parsing** : Extraire des données depuis des strings
- **Manipulation de strings** : Split, Trim, Contains
- **Conversion de types** : String → Int

---

## 6. Étape 4 : Logique métier

### 🎯 Objectif

**Créer une boucle de monitoring continu qui mesure le signal périodiquement.**

### 💡 Pourquoi cette étape ?

C'est la logique métier : ce que fait réellement l'application.

### 🔍 Concepts clés

#### 1. Boucle infinie

```go
for {
    // Code à répéter
    time.Sleep(5 * time.Second)
}
```

#### 2. Gestion des interruptions (Ctrl+C)

**En Go :**

```go
import (
    "os"
    "os/signal"
    "syscall"
)

// Créer un channel pour les signaux
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

// Attendre un signal
<-sigChan  // Bloque jusqu'à recevoir Ctrl+C
```

#### 3. Ticker pour intervalle régulier

```go
ticker := time.NewTicker(5 * time.Second)
defer ticker.Stop()

for {
    select {
    case <-ticker.C:
        // Code à exécuter toutes les 5 secondes
    case <-sigChan:
        // Interruption (Ctrl+C)
        return
    }
}
```

### 📝 Code implémenté

```go
// monitor/signal.go

func StartMonitoring(port *os.File, interval time.Duration) error {
    // 1. Gérer les interruptions
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    // 2. Créer un ticker
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    
    // 3. Boucle de monitoring
    for {
        select {
        case <-ticker.C:
            // Faire une mesure
            signal, err := MonitorOnce(port)
            if err != nil {
                log.Printf("Erreur: %v", err)
                continue
            }
            
            // Afficher le résultat
            percentage := parser.SignalToPercentage(signal)
            log.Printf("Signal: %d (%.0f%%)", signal, float64(percentage))
            
        case <-sigChan:
            // Arrêt avec Ctrl+C
            return nil
        }
    }
}
```

**Pourquoi `select` ?**

`select` permet d'attendre plusieurs channels en même temps :
- `ticker.C` : Intervalle régulier
- `sigChan` : Interruption (Ctrl+C)

**Pourquoi `continue` après une erreur ?**

Pour continuer le monitoring même si une mesure échoue.

### ✅ Ce qu'on apprend

- **Boucles infinies** : Répéter du code indéfiniment
- **Gestion d'interruptions** : Arrêter proprement avec Ctrl+C
- **Ticker** : Exécuter du code à intervalle régulier
- **Select** : Gérer plusieurs channels

---

## 7. Étape 5 : Alertes et historique

### 🎯 Objectif

**Générer des alertes si signal faible et sauvegarder l'historique.**

### 💡 Pourquoi cette étape ?

Pour rendre l'application utile : surveiller et historiser.

### 🔍 Concepts clés

#### 1. Alertes conditionnelles

**Logique :**
- Si signal < 5 → Alerte critique
- Si signal < 10 → Alerte faible
- Si signal < 15 → Attention
- Sinon → Pas d'alerte

#### 2. Sauvegarde dans un fichier

**Concepts :**
- Ouvrir un fichier en mode append (ajouter à la fin)
- Formater les données avec timestamp
- Un fichier par jour (facilite la consultation)

#### 3. Format des logs

```
2024-01-15 10:30:00 - Signal: 25 (81%)
2024-01-15 10:30:05 - Signal: 24 (77%)
```

### 📝 Code implémenté

```go
// monitor/signal.go

func checkSignalAlert(signal int) string {
    switch {
    case signal < 5:
        return "⚠️  ALERTE CRITIQUE: Signal très faible (< 5) !"
    case signal < 10:
        return "⚠️  ALERTE: Signal faible (< 10) !"
    case signal < 15:
        return "⚠️  ATTENTION: Signal moyen (10-15)"
    default:
        return "" // Pas d'alerte
    }
}

func saveToHistory(signal int, timestamp time.Time) error {
    // Créer le dossier logs
    logsDir := "logs"
    os.MkdirAll(logsDir, 0755)
    
    // Créer le nom du fichier avec la date
    dateStr := timestamp.Format("2006-01-02")
    filename := filepath.Join(logsDir, fmt.Sprintf("history-%s.log", dateStr))
    
    // Ouvrir en mode append
    file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer file.Close()
    
    // Formater et écrire
    percentage := parser.SignalToPercentage(signal)
    timestampStr := timestamp.Format("2006-01-02 15:04:05")
    line := fmt.Sprintf("%s - Signal: %d (%.0f%%)\n", timestampStr, signal, float64(percentage))
    
    file.WriteString(line)
    return nil
}
```

**Pourquoi un fichier par jour ?**

Pour faciliter la consultation : un fichier par jour est plus facile à gérer qu'un seul gros fichier.

**Pourquoi mode append ?**

Pour ajouter à la fin du fichier sans écraser les données précédentes.

### ✅ Ce qu'on apprend

- **Alertes conditionnelles** : Détecter des situations critiques
- **Sauvegarde de fichiers** : Persister des données
- **Formatage de données** : Créer des logs lisibles

---

## 8. Philosophie de développement

### 🎯 La méthodologie "Première pierre"

**Principe :** Commencer par l'infrastructure, pas par l'interface.

#### Ordre de développement

1. **Connexion à l'équipement** (infrastructure)
   - Sans connexion, rien ne fonctionne
   - C'est la base

2. **Communication basique** (protocole)
   - Envoyer une commande simple
   - Lire la réponse
   - Vérifier que ça fonctionne

3. **Parsing de réponses** (extraction)
   - Extraire les données utiles
   - Valider les formats

4. **Logique métier** (orchestration)
   - Créer la boucle de monitoring
   - Gérer les interruptions

5. **Monitoring et alertes** (surveillance)
   - Ajouter les alertes
   - Sauvegarder l'historique

### 🔄 Comparaison : Web vs Systèmes

| Aspect | Web | Systèmes |
|--------|-----|----------|
| **Démarrage** | API REST | Connexion équipement |
| **Interface** | Navigateur | Équipement (modem) |
| **Test** | `curl http://localhost:3000` | Connexion série |
| **Première pierre** | Serveur web | Port série |

### 💡 Pourquoi cette approche ?

- **Systèmes** : On dépend de l'équipement physique
- **Web** : On dépend du navigateur (toujours disponible)

Sans équipement connecté, pas de test possible.

---

## 9. Concepts clés

### 🔌 Port série

**Définition :** Interface de communication où les données sont envoyées bit par bit.

**Sous Linux :** Représenté comme un fichier dans `/dev/` (ex: `/dev/ttyUSB0`)

**Utilisation :** Communication avec équipements (modems, capteurs, etc.)

### 📡 Commandes AT

**Définition :** Protocole de communication avec les modems.

**Format :** `AT` suivi de la commande, terminé par `\n`

**Exemples :**
- `AT` → Test de connexion
- `AT+CSQ` → Qualité du signal
- `AT+CGMI` → Fabricant

### 🔄 Parsing

**Définition :** Analyser une chaîne de caractères pour en extraire des informations.

**Exemple :**
- Input : `"+CSQ: 25,99\nOK\n"`
- Output : `25` (valeur du signal)

### 📊 Monitoring

**Définition :** Surveiller un système en temps réel.

**Dans ce projet :** Mesurer le signal périodiquement et alerter si problème.

### 📝 Logs

**Définition :** Enregistrer les événements pour analyse ultérieure.

**Dans ce projet :** Sauvegarder chaque mesure avec timestamp.

---

## 🎓 Résumé

### Ce qu'on a appris

1. **Développement logiciel (systèmes)** : Commencer par l'infrastructure
2. **Connexion série** : Ouvrir un périphérique sous Linux
3. **Communication AT** : Envoyer/recevoir des commandes
4. **Parsing** : Extraire des données depuis des strings
5. **Monitoring** : Surveiller en temps réel
6. **Alertes** : Détecter des situations critiques
7. **Historique** : Sauvegarder des données

### Principes clés

- **"Tout est un fichier"** : Concept fondamental Unix/Linux
- **Première pierre** : Infrastructure d'abord, interface ensuite
- **Parsing** : Extraire les données utiles
- **Monitoring** : Surveiller en temps réel
- **Gestion d'erreurs** : Prévoir les cas d'erreur

---

## 📚 Pour aller plus loin

### Concepts avancés

- **Goroutines** : Paralléliser le monitoring
- **Channels** : Communication entre goroutines
- **Context** : Gestion des timeouts et annulations
- **Tests unitaires** : Tester chaque fonction
- **Configuration** : Fichiers de configuration

### Projets similaires

- **Monitoring réseau** : Surveiller le trafic réseau
- **Monitoring capteurs** : Surveiller des capteurs IoT
- **Monitoring serveurs** : Surveiller des serveurs distants

---

**Fait avec ❤️ pour apprendre le développement logiciel (systèmes)**

