package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func showMenu() {
	fmt.Println("\n=== MENU PRINCIPAL ===")
	fmt.Println("A - Analyse d'un fichier")
	fmt.Println("B - Analyse multi-fichiers")
	fmt.Println("C - Analyser une page Wikipédia")
	fmt.Println("D - ProcessOps")
	fmt.Println("E - SecureOps")
	fmt.Println("Q - Quitter")
	fmt.Print("Votre choix : ")
}

func main() {
	configPath := flag.String("config", "config.json", "Chemin vers le fichier de configuration")
	flag.Parse()

	config := loadConfig(*configPath)
	fmt.Println("Configuration chargée depuis", *configPath)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		showMenu()
		scanner.Scan()
		choix := strings.ToUpper(strings.TrimSpace(scanner.Text()))

		switch choix {
		case "A":
			choixA(scanner, config)
		case "B":
			choixB(scanner, config)
		case "C":
			choixC(scanner, config)
		case "D":
			choixD(scanner)
		case "E":
			choixE(scanner, config)
		case "Q":
			fmt.Println("Au revoir !")
			os.Exit(0)
		default:
			fmt.Println("Choix invalide, réessayez.")
		}
	}
}