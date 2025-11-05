package communication

import (
	"log"
	"os"
	"time"
)

// SendCommand envoie une commande AT au modem via le port série
// Le port série doit être ouvert et passé en paramètre
// La commande est automatiquement suivie de \n (retour à la ligne)
func SendCommand(serialPort *os.File, command string) error {
	// Ajouter automatiquement \n à la fin de la commande
	// Les commandes AT nécessitent toujours un retour à la ligne
	commandWithNewline := command + "\n"

	// Écrire la commande sur le port série
	_, err := serialPort.Write([]byte(commandWithNewline))
	if err != nil {
		log.Printf("Erreur lors de l'envoi de la commande '%s': %v", command, err)
		return err
	}

	log.Printf("Commande envoyée: %s", command)
	return nil
}

// ReadResponse lit la réponse du modem depuis le port série
// Utilise un buffer de taille fixe au lieu de ReadAll() pour éviter les blocages
// Retourne la réponse complète ou une erreur
func ReadResponse(serialPort *os.File) (string, error) {
	// Buffer de 1024 octets pour lire la réponse
	buffer := make([]byte, 1024)

	// Lire les données du port série
	// Read() bloque jusqu'à ce qu'il y ait des données disponibles
	n, err := serialPort.Read(buffer)
	if err != nil {
		log.Printf("Erreur lors de la lecture de la réponse: %v", err)
		return "", err
	}

	// Convertir les octets en string (seulement les n premiers octets lus)
	response := string(buffer[:n])

	log.Printf("Réponse reçue: %s", response)
	return response, nil
}

// SendAndReadCommand envoie une commande AT et lit la réponse
// Le port série doit être ouvert et passé en paramètre
// Attend 100ms après l'envoi pour laisser le modem traiter la commande
func SendAndReadCommand(serialPort *os.File, command string) (string, error) {
	// 1. Envoyer la commande
	err := SendCommand(serialPort, command)
	if err != nil {
		return "", err
	}

	// 2. Attendre un peu pour que le modem traite la commande
	// Les modems peuvent prendre du temps pour répondre
	time.Sleep(100 * time.Millisecond)

	// 3. Lire la réponse
	response, err := ReadResponse(serialPort)
	if err != nil {
		return "", err
	}

	return response, nil
}
