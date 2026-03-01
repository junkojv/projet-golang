package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func journaliser(action string, config Config) {
	auditPath := config.OutDir + "/audit.log"
	file, err := os.OpenFile(auditPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erreur écriture audit.log :", err)
		return
	}
	defer file.Close()

	ligne := time.Now().Format("02/01/2006 15:04:05") + " — " + action + "\n"
	file.WriteString(ligne)
}

func verrouillerFichier(scanner *bufio.Scanner, config Config) {
	fmt.Print("Nom du fichier à verrouiller : ")
	scanner.Scan()
	nom := strings.TrimSpace(scanner.Text())
	if nom == "" {
		fmt.Println("Nom invalide.")
		return
	}

	lockPath := config.OutDir + "/" + nom + ".lock"

	if _, err := os.Stat(lockPath); err == nil {
		fmt.Println("Fichier déjà verrouillé.")
		return
	}

	file, err := os.Create(lockPath)
	if err != nil {
		fmt.Println("Erreur création du verrou :", err)
		return
	}
	file.Close()

	fmt.Println("Fichier verrouillé →", lockPath)
	journaliser("LOCK "+nom, config)
}

func deverrouillerFichier(scanner *bufio.Scanner, config Config) {
	fmt.Print("Nom du fichier à déverrouiller : ")
	scanner.Scan()
	nom := strings.TrimSpace(scanner.Text())
	if nom == "" {
		fmt.Println("Nom invalide.")
		return
	}

	lockPath := config.OutDir + "/" + nom + ".lock"

	_, statErr := os.Stat(lockPath)
	if os.IsNotExist(statErr) {
		fmt.Println("Fichier non verrouillé.")
		return
	}

	err := os.Remove(lockPath)
	if err != nil {
		fmt.Println("Erreur suppression du verrou :", err)
		return
	}

	fmt.Println("Fichier déverrouillé →", nom)
	journaliser("UNLOCK "+nom, config)
}

func rendreReadOnly(scanner *bufio.Scanner, config Config) {
	fmt.Print("Chemin du fichier à rendre read-only : ")
	scanner.Scan()
	path := strings.TrimSpace(scanner.Text())
	if path == "" {
		fmt.Println("Chemin invalide.")
		return
	}

	err := os.Chmod(path, 0444)
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println("Fichier rendu read-only →", path)
	journaliser("READ-ONLY "+path, config)
}

func verifierPermissions(scanner *bufio.Scanner) {
	fmt.Print("Chemin du fichier à vérifier : ")
	scanner.Scan()
	path := strings.TrimSpace(scanner.Text())
	if path == "" {
		fmt.Println("Chemin invalide.")
		return
	}

	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("Erreur : fichier introuvable.")
		return
	}

	mode := info.Mode()
	fmt.Println("\n--- Permissions ---")
	fmt.Println("Fichier :", path)
	fmt.Println("Permissions :", mode)

	if mode&0200 == 0 {
		fmt.Println("WARN : fichier en lecture seule !")
	} else {
		fmt.Println("OK : fichier accessible en écriture.")
	}
}

func showMenuSecureOps() {
	fmt.Println("\n=== SECUREOPS ===")
	fmt.Println("1 - Verrouiller un fichier")
	fmt.Println("2 - Déverrouiller un fichier")
	fmt.Println("3 - Rendre un fichier read-only")
	fmt.Println("4 - Vérifier les permissions d'un fichier")
	fmt.Println("R - Retour au menu principal")
	fmt.Print("Votre choix : ")
}

func choixE(scanner *bufio.Scanner, config Config) {
	for {
		showMenuSecureOps()
		scanner.Scan()
		choix := strings.ToUpper(strings.TrimSpace(scanner.Text()))

		switch choix {
		case "1":
			verrouillerFichier(scanner, config)
		case "2":
			deverrouillerFichier(scanner, config)
		case "3":
			rendreReadOnly(scanner, config)
		case "4":
			verifierPermissions(scanner)
		case "R":
			return
		default:
			fmt.Println("Choix invalide, réessayez.")
		}
	}
}