package parser

import (
	"errors"
	"strconv"
	"strings"
)

func ParseCSQ(response string) (int, error) {
	// 1. Nettoyer la réponse (enlever \n et espaces)
	response = strings.TrimSpace(response)

	// 2 Trouver la ligne qui contient "+CSQ:"
	lines := strings.Split(response, "\n")
	for _, line := range lines {
		if strings.Contains(line, "+CSQ:") {
			// 3. Extraire la valeur de la réponse
			// "+CSQ: 25,99" → "25"
			parts := strings.Split(line, ":")
			if len(parts) < 2 {
				return 0, errors.New("invalid CSQ response: format incorrect")
			}

			// " 25,99" → "25,99" → "25"
			valueStr := strings.TrimSpace(parts[1])
			signalStr := strings.Split(valueStr, ",")[0]

			// 4. Convertir string → int
			signal, err := strconv.Atoi(signalStr)
			if err != nil {
				return 0, errors.New("invalid CSQ response")
			}

			return signal, nil
		}
	}
	return 0, errors.New("+CSQ: not found in response")
}

// SignalToPercentage convertit la valeur du signal (0-31) en pourcentage (0-100%)
// Les modems 4G/LTE utilisent une échelle de 0 à 31 pour le signal
// 0 = pas de signal, 31 = signal maximal
func SignalToPercentage(signal int) int {
	// Vérifier que le signal est dans la plage valide (0-31)
	switch {
	case signal < 0:
		return 0
	case signal > 31:
		return 100
	default:
		// Convertir 0-31 en 0-100%
		// Formule : (signal / 31) * 100
		percentage := (signal * 100) / 31
		return percentage
	}
}

// IsOK vérifie si la réponse du modem contient "OK"
// Les commandes AT retournent "OK" si elles réussissent
func IsOK(response string) bool {
	// Nettoyer la réponse et vérifier si elle contient "OK"
	response = strings.TrimSpace(response)
	response = strings.ToUpper(response) // Convertir en majuscules pour être sûr

	// Vérifier si la réponse contient "OK"
	return strings.Contains(response, "OK")
}
