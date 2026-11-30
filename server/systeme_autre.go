//go:build !linux

package main

import "errors"

// partDisque : le serveur tourne sous Linux (pi-appliance) ; ailleurs, pas
// de mesure du disque.
func partDisque(string) (float64, error) {
	return 0, errors.New("mesure du disque sous Linux seulement")
}
