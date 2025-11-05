package monitor

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"modem-monitor/communication"
	"modem-monitor/parser"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// MonitorOnce fait une mesure de signal depuis le modem
// Retourne la valeur du signal (0-31) ou une erreur
func MonitorOnce(port *os.File) (int, error) {
	// 1. Envoyer AT+CSQ et lire la réponse
	response, err := communication.SendAndReadCommand(port, "AT+CSQ")
	if err != nil {
		return 0, err
	}

	// 2. Vérifier si la réponse est OK
	if !parser.IsOK(response) {
		return 0, errors.New("réponse non OK")
	}

	// 3. Parser la réponse pour extraire le signal
	signal, err := parser.ParseCSQ(response)
	if err != nil {
		return 0, err
	}

	return signal, nil
}

// checkSignalAlert vérifie si le signal est faible et retourne un message d'alerte
// Retourne une string vide si le signal est normal
func checkSignalAlert(signal int) string {
	switch {
	case signal < 5:
		return "⚠️  ALERTE CRITIQUE: Signal très faible (< 5) !"
	case signal < 10:
		return "⚠️  ALERTE: Signal faible (< 10) !"
	case signal < 15:
		return "⚠️  ATTENTION: Signal moyen (10-15)"
	default:
		return "" // Signal normal, pas d'alerte
	}
}

// saveToHistory sauvegarde une mesure dans le fichier d'historique
// Format: timestamp - Signal: valeur (pourcentage)
func saveToHistory(signal int, timestamp time.Time) error {
	// Créer le dossier logs s'il n'existe pas
	logsDir := "logs"
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return fmt.Errorf("erreur création dossier logs: %v", err)
	}

	// Créer le nom du fichier avec la date (ex: history-2024-01-15.log)
	dateStr := timestamp.Format("2006-01-02")
	filename := filepath.Join(logsDir, fmt.Sprintf("history-%s.log", dateStr))

	// Ouvrir le fichier en mode append (ajouter à la fin)
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("erreur ouverture fichier: %v", err)
	}
	defer file.Close()

	// Formater la ligne avec timestamp et signal
	percentage := parser.SignalToPercentage(signal)
	timestampStr := timestamp.Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("%s - Signal: %d (%.0f%%)\n", timestampStr, signal, float64(percentage))

	// Écrire dans le fichier
	if _, err := file.WriteString(line); err != nil {
		return fmt.Errorf("erreur écriture fichier: %v", err)
	}

	return nil
}

// StartMonitoring démarre une boucle de monitoring du signal en temps réel
// Demande le signal toutes les X secondes (interval)
// S'arrête proprement avec Ctrl+C
func StartMonitoring(port *os.File, interval time.Duration) error {
	log.Printf("Démarrage du monitoring (intervalle: %v)...", interval)

	// 1. Créer un channel pour recevoir les signaux d'interruption (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 2. Créer un ticker pour déclencher une mesure à intervalle régulier
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 3. Boucle de monitoring
	for {
		select {
		case <-ticker.C:
			// Faire une mesure de signal
			signal, err := MonitorOnce(port)
			if err != nil {
				log.Printf("Erreur lors de la mesure: %v", err)
				continue // Continuer malgré l'erreur
			}

			// Obtenir le timestamp actuel
			now := time.Now()

			// Afficher le résultat avec le pourcentage
			percentage := parser.SignalToPercentage(signal)
			log.Printf("Signal: %d (%.0f%%)", signal, float64(percentage))

			// Vérifier les alertes de signal faible
			alert := checkSignalAlert(signal)
			if alert != "" {
				log.Print(alert)
			}

			// Sauvegarder dans l'historique
			if err := saveToHistory(signal, now); err != nil {
				log.Printf("Erreur sauvegarde historique: %v", err)
				// On continue même si la sauvegarde échoue
			}

		case <-sigChan:
			// Interruption reçue (Ctrl+C)
			log.Println("Arrêt du monitoring...")
			return nil
		}
	}
}

// MonitorOnceTest simule une mesure de signal (mode test)
// Génère des valeurs de signal aléatoires pour tester le code sans modem
func MonitorOnceTest() (int, error) {
	// Simuler une valeur de signal entre 0 et 31
	// Pour tester les alertes, on génère parfois des valeurs faibles
	rand.Seed(time.Now().UnixNano())

	// Générer des valeurs variées pour tester différents scénarios
	// 70% de chance d'avoir un signal normal (15-31)
	// 20% de chance d'avoir un signal moyen (10-15)
	// 10% de chance d'avoir un signal faible (0-10)
	chance := rand.Float32()
	var signal int

	switch {
	case chance < 0.7:
		// Signal normal (15-31)
		signal = rand.Intn(17) + 15 // 15 à 31
	case chance < 0.9:
		// Signal moyen (10-15)
		signal = rand.Intn(6) + 10 // 10 à 15
	default:
		// Signal faible (0-10) pour tester les alertes
		signal = rand.Intn(11) // 0 à 10
	}

	log.Printf("[MODE TEST] Signal simulé: %d", signal)
	return signal, nil
}

// StartMonitoringTest démarre un monitoring en mode test (simulation)
// Simule un modem pour tester le code sans matériel
// Ne nécessite pas de port série
func StartMonitoringTest(interval time.Duration) error {
	log.Printf("=== MODE TEST/SIMULATION ===")
	log.Printf("Démarrage du monitoring TEST (intervalle: %v)...", interval)
	log.Printf("Le signal sera simulé (pas de modem réel nécessaire)")

	// 1. Créer un channel pour recevoir les signaux d'interruption (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 2. Créer un ticker pour déclencher une mesure à intervalle régulier
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 3. Boucle de monitoring (même logique que StartMonitoring)
	for {
		select {
		case <-ticker.C:
			// Faire une mesure de signal simulée
			signal, err := MonitorOnceTest()
			if err != nil {
				log.Printf("Erreur lors de la mesure: %v", err)
				continue // Continuer malgré l'erreur
			}

			// Obtenir le timestamp actuel
			now := time.Now()

			// Afficher le résultat avec le pourcentage
			percentage := parser.SignalToPercentage(signal)
			log.Printf("Signal: %d (%.0f%%)", signal, float64(percentage))

			// Vérifier les alertes de signal faible
			alert := checkSignalAlert(signal)
			if alert != "" {
				log.Print(alert)
			}

			// Sauvegarder dans l'historique
			if err := saveToHistory(signal, now); err != nil {
				log.Printf("Erreur sauvegarde historique: %v", err)
				// On continue même si la sauvegarde échoue
			}

		case <-sigChan:
			// Interruption reçue (Ctrl+C)
			log.Println("Arrêt du monitoring...")
			return nil
		}
	}
}
