package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

func listerProcessus() {
	var out []byte
	var err error

	if runtime.GOOS == "windows" {
		out, err = exec.Command("tasklist", "/FO", "CSV").Output()
	} else {
		out, err = exec.Command("ps", "-Ao", "pid,comm").Output()
	}

	if err != nil {
		fmt.Println("Erreur lors de la récupération des processus :", err)
		return
	}

	fmt.Println("\n--- Liste des processus (top 10) ---")
	fmt.Printf("%-35s %-10s\n", "Nom", "PID")
	fmt.Println(strings.Repeat("-", 45))

	lignes := strings.Split(string(out), "\n")
	count := 0

	if runtime.GOOS == "windows" {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Split(ligne, "\",\"")
			if len(parts) < 2 {
				continue
			}
			nom := strings.Trim(parts[0], "\"")
			pid := strings.Trim(parts[1], "\"")
			fmt.Printf("%-35s %-10s\n", nom, pid)
			count++
			if count >= 10 {
				break
			}
		}
	} else {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Fields(ligne)
			if len(parts) < 2 {
				continue
			}
			pid := parts[0]
			nom := parts[1]
			fmt.Printf("%-35s %-10s\n", nom, pid)
			count++
			if count >= 10 {
				break
			}
		}
	}
}

func rechercherProcessus(scanner *bufio.Scanner) {
	fmt.Print("Mot-clé à rechercher : ")
	scanner.Scan()
	motCle := strings.ToLower(strings.TrimSpace(scanner.Text()))

	var out []byte
	var err error

	if runtime.GOOS == "windows" {
		out, err = exec.Command("tasklist", "/FO", "CSV").Output()
	} else {
		out, err = exec.Command("ps", "-Ao", "pid,comm").Output()
	}

	if err != nil {
		fmt.Println("Erreur lors de la récupération des processus :", err)
		return
	}

	lignes := strings.Split(string(out), "\n")
	fmt.Println("\n--- Processus correspondants ---")
	fmt.Printf("%-35s %-10s\n", "Nom", "PID")
	fmt.Println(strings.Repeat("-", 45))

	nbTrouves := 0

	if runtime.GOOS == "windows" {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Split(ligne, "\",\"")
			if len(parts) < 2 {
				continue
			}
			nom := strings.Trim(parts[0], "\"")
			pid := strings.Trim(parts[1], "\"")
			if strings.Contains(strings.ToLower(nom), motCle) {
				fmt.Printf("%-35s %-10s\n", nom, pid)
				nbTrouves++
			}
		}
	} else {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Fields(ligne)
			if len(parts) < 2 {
				continue
			}
			pid := parts[0]
			nom := parts[1]
			if strings.Contains(strings.ToLower(nom), motCle) {
				fmt.Printf("%-35s %-10s\n", nom, pid)
				nbTrouves++
			}
		}
	}

	if nbTrouves == 0 {
		fmt.Printf("Aucun processus contenant \"%s\" trouvé.\n", motCle)
	}
}

func trouverNomProcessus(pid string) string {
	var out []byte
	var err error

	if runtime.GOOS == "windows" {
		out, err = exec.Command("tasklist", "/FO", "CSV").Output()
	} else {
		out, err = exec.Command("ps", "-Ao", "pid,comm").Output()
	}

	if err != nil {
		return "inconnu"
	}

	lignes := strings.Split(string(out), "\n")

	if runtime.GOOS == "windows" {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Split(ligne, "\",\"")
			if len(parts) < 2 {
				continue
			}
			nom := strings.Trim(parts[0], "\"")
			p := strings.Trim(parts[1], "\"")
			if p == pid {
				return nom
			}
		}
	} else {
		for _, ligne := range lignes[1:] {
			ligne = strings.TrimSpace(ligne)
			if ligne == "" {
				continue
			}
			parts := strings.Fields(ligne)
			if len(parts) < 2 {
				continue
			}
			if parts[0] == pid {
				return parts[1]
			}
		}
	}

	return "inconnu"
}

func killerProcessus(scanner *bufio.Scanner) {
	fmt.Print("PID du processus à killer : ")
	scanner.Scan()
	pid := strings.TrimSpace(scanner.Text())

	if pid == "" {
		fmt.Println("Erreur : PID vide.")
		return
	}

	_, err := strconv.Atoi(pid)
	if err != nil {
		fmt.Println("Erreur : PID invalide, ce doit être un nombre entier.")
		return
	}

	nom := trouverNomProcessus(pid)
	if nom == "inconnu" {
		fmt.Println("Erreur : aucun processus trouvé avec le PID", pid, "(déjà terminé ou inexistant).")
		return
	}

	fmt.Printf("Processus : %s (PID %s)\n", nom, pid)
	fmt.Print("Confirmer le kill ? (yes/no) : ")
	scanner.Scan()
	confirmation := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if confirmation != "yes" {
		fmt.Println("Kill annulé.")
		return
	}

	var killErr error
	if runtime.GOOS == "windows" {
		killErr = exec.Command("taskkill", "/PID", pid, "/T").Run()
	} else {
		killErr = exec.Command("kill", pid).Run()
	}

	if killErr != nil {
		errMsg := killErr.Error()
		if strings.Contains(errMsg, "Access") || strings.Contains(errMsg, "access") || strings.Contains(errMsg, "privilege") {
			fmt.Println("Erreur : droits insuffisants pour killer ce processus.")
		} else if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "introuvable") {
			fmt.Println("Erreur : processus déjà terminé.")
		} else {
			fmt.Println("Erreur lors du kill :", killErr)
		}
		return
	}

	fmt.Printf("Processus %s (PID %s) terminé avec succès.\n", nom, pid)
}

func showMenuProcessOps() {
	fmt.Println("\n=== PROCESSOPS ===")
	fmt.Println("1 - Lister les processus")
	fmt.Println("2 - Rechercher un processus")
	fmt.Println("3 - Killer un processus")
	fmt.Println("R - Retour au menu principal")
	fmt.Print("Votre choix : ")
}

func choixD(scanner *bufio.Scanner) {
	for {
		showMenuProcessOps()
		scanner.Scan()
		choix := strings.ToUpper(strings.TrimSpace(scanner.Text()))

		switch choix {
		case "1":
			listerProcessus()
		case "2":
			rechercherProcessus(scanner)
		case "3":
			killerProcessus(scanner)
		case "R":
			return
		default:
			fmt.Println("Choix invalide, réessayez.")
		}
	}
}