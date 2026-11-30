package main

import "syscall"

// partDisque : part occupée du système de fichiers de [chemin], en %, comme
// df (blocs libres pour un utilisateur ordinaire).
func partDisque(chemin string) (float64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(chemin, &s); err != nil {
		return 0, err
	}
	utilise := float64(s.Blocks - s.Bfree)
	total := utilise + float64(s.Bavail)
	if total <= 0 {
		return 0, nil
	}
	return 100 * utilise / total, nil
}
