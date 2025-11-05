package main

import (
	"log"
	"modem-monitor/connection"
	"modem-monitor/monitor"
	"os"
	"time"
)

// openModemConnection ouvre une connexion série au modem USB
// Retourne le port série ouvert et une erreur si l'ouverture échoue
func openModemConnection(portPath string) (*os.File, error) {
	log.Printf("Ouverture de la connexion au modem sur %s...", portPath)
	port, err := connection.OpenSerialPort(portPath)
	if err != nil {
		log.Printf("Erreur lors de l'ouverture du port: %v", err)
		return nil, err
	}
	log.Println("Connexion au modem établie avec succès")
	return port, nil
}

func main() {
	// Mode test : utiliser --test pour tester sans modem
	// Exemple: go run main.go --test
	testMode := false
	if len(os.Args) > 1 && os.Args[1] == "--test" {
		testMode = true
	}

	if testMode {
		// MODE TEST: Simulation sans modem
		log.Println("=== MODE TEST/SIMULATION ===")
		log.Println("Pas de modem nécessaire, simulation activée")

		// Démarrer le monitoring test (toutes les 5 secondes)
		err := monitor.StartMonitoringTest(5 * time.Second)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		// MODE RÉEL: Avec modem USB
		// 1. Ouvrir le port série
		port, err := openModemConnection("/dev/ttyUSB0")
		if err != nil {
			log.Fatal(err)
		}
		defer port.Close()

		// 2. Démarrer le monitoring continu (toutes les 5 secondes)
		// Le monitoring s'arrêtera avec Ctrl+C
		err = monitor.StartMonitoring(port, 5*time.Second)
		if err != nil {
			log.Fatal(err)
		}
	}

	log.Println("Monitoring terminé")
}
