package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func infoFichier(path string) {
	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("Erreur : fichier introuvable ou inaccessible.")
		return
	}
	if info.IsDir() {
		fmt.Println("Erreur : c'est un dossier, pas un fichier.")
		return
	}

	fmt.Println("\n--- Infos fichier ---")
	fmt.Println("Nom        :", info.Name())
	fmt.Println("Taille     :", info.Size(), "octets")
	fmt.Println("Modifié le :", info.ModTime().Format("02/01/2006 15:04:05"))

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	nbLignes := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		nbLignes++
	}
	fmt.Println("Nb lignes  :", nbLignes)
}

func statsMots(path string) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	nbMots := 0
	totalLongueur := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		mots := strings.Fields(scanner.Text())
		for _, mot := range mots {
			estNumerique := true
			for _, c := range mot {
				if c < '0' || c > '9' {
					estNumerique = false
					break
				}
			}
			if !estNumerique {
				nbMots++
				totalLongueur += len(mot)
			}
		}
	}

	moyenneLongueur := 0.0
	if nbMots > 0 {
		moyenneLongueur = float64(totalLongueur) / float64(nbMots)
	}

	fmt.Println("\n--- Stats mots ---")
	fmt.Println("Nb mots (sans numériques) :", nbMots)
	fmt.Printf("Longueur moyenne           : %.2f caractères\n", moyenneLongueur)
}

func compterLignesMotCle(path string, scanner *bufio.Scanner) {
	fmt.Print("Mot-clé à rechercher : ")
	scanner.Scan()
	motCle := strings.TrimSpace(scanner.Text())

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	nbLignes := 0
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		if strings.Contains(fileScanner.Text(), motCle) {
			nbLignes++
		}
	}

	fmt.Printf("Nombre de lignes contenant \"%s\" : %d\n", motCle, nbLignes)
}

func filtrerLignes(path string, scanner *bufio.Scanner, config Config) {
	fmt.Print("Mot-clé pour filtrer : ")
	scanner.Scan()
	motCle := strings.TrimSpace(scanner.Text())

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	outPath := config.OutDir + "/filtered.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier de sortie.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	nbLignes := 0
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		ligne := fileScanner.Text()
		if strings.Contains(ligne, motCle) {
			writer.WriteString(ligne + "\n")
			nbLignes++
		}
	}
	writer.Flush()

	fmt.Printf("%d ligne(s) écrite(s) dans %s\n", nbLignes, outPath)
}

func filtrerLignesNot(path string, scanner *bufio.Scanner, config Config) {
	fmt.Print("Mot-clé pour filtrer (exclusion) : ")
	scanner.Scan()
	motCle := strings.TrimSpace(scanner.Text())

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	outPath := config.OutDir + "/filtered_not.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier de sortie.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	nbLignes := 0
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		ligne := fileScanner.Text()
		if !strings.Contains(ligne, motCle) {
			writer.WriteString(ligne + "\n")
			nbLignes++
		}
	}
	writer.Flush()

	fmt.Printf("%d ligne(s) écrite(s) dans %s\n", nbLignes, outPath)
}

func head(path string, scanner *bufio.Scanner, config Config) {
	fmt.Print("Nombre de lignes (N) : ")
	scanner.Scan()
	nStr := strings.TrimSpace(scanner.Text())
	n, err := strconv.Atoi(nStr)
	if err != nil || n <= 0 {
		fmt.Println("Nombre invalide.")
		return
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	outPath := config.OutDir + "/head.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier de sortie.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	nbLignes := 0
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() && nbLignes < n {
		writer.WriteString(fileScanner.Text() + "\n")
		nbLignes++
	}
	writer.Flush()

	fmt.Printf("%d ligne(s) écrite(s) dans %s\n", nbLignes, outPath)
}

func tail(path string, scanner *bufio.Scanner, config Config) {
	fmt.Print("Nombre de lignes (N) : ")
	scanner.Scan()
	nStr := strings.TrimSpace(scanner.Text())
	n, err := strconv.Atoi(nStr)
	if err != nil || n <= 0 {
		fmt.Println("Nombre invalide.")
		return
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture fichier.")
		return
	}
	defer file.Close()

	var lignes []string
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		lignes = append(lignes, fileScanner.Text())
	}

	debut := len(lignes) - n
	if debut < 0 {
		debut = 0
	}
	dernieres := lignes[debut:]

	outPath := config.OutDir + "/tail.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier de sortie.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	for _, ligne := range dernieres {
		writer.WriteString(ligne + "\n")
	}
	writer.Flush()

	fmt.Printf("%d ligne(s) écrite(s) dans %s\n", len(dernieres), outPath)
}

func analyserFichier(path string) (int, int, float64) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, 0
	}
	defer file.Close()

	nbLignes := 0
	nbMots := 0
	totalLongueur := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		nbLignes++
		mots := strings.Fields(scanner.Text())
		for _, mot := range mots {
			estNumerique := true
			for _, c := range mot {
				if c < '0' || c > '9' {
					estNumerique = false
					break
				}
			}
			if !estNumerique {
				nbMots++
				totalLongueur += len(mot)
			}
		}
	}

	moyenne := 0.0
	if nbMots > 0 {
		moyenne = float64(totalLongueur) / float64(nbMots)
	}
	return nbLignes, nbMots, moyenne
}

func batch(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nRépertoire à analyser (entrée = défaut) : ")
	scanner.Scan()
	dir := strings.TrimSpace(scanner.Text())
	if dir == "" {
		dir = config.BaseDir
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("Erreur : répertoire introuvable ou inaccessible.")
		return
	}

	fmt.Println("\n--- Batch analyse ---")
	nbFichiers := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			path := dir + "/" + entry.Name()
			nbLignes, nbMots, moyenne := analyserFichier(path)
			fmt.Printf("Fichier : %-20s | Lignes : %d | Mots : %d | Moy : %.2f\n", entry.Name(), nbLignes, nbMots, moyenne)
			nbFichiers++
		}
	}

	if nbFichiers == 0 {
		fmt.Println("Aucun fichier .txt trouvé dans ce répertoire.")
	}
}

func rapport(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nRépertoire pour le rapport (entrée = défaut) : ")
	scanner.Scan()
	dir := strings.TrimSpace(scanner.Text())
	if dir == "" {
		dir = config.BaseDir
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("Erreur : répertoire introuvable ou inaccessible.")
		return
	}

	outPath := config.OutDir + "/report.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création rapport.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	writer.WriteString("=== RAPPORT GLOBAL ===\n")
	writer.WriteString("Généré le : " + time.Now().Format("02/01/2006 15:04:05") + "\n")
	writer.WriteString("Répertoire : " + dir + "\n\n")

	nbFichiers := 0
	totalLignes := 0
	totalMots := 0

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			path := dir + "/" + entry.Name()
			info, _ := os.Stat(path)
			nbLignes, nbMots, moyenne := analyserFichier(path)

			writer.WriteString("Fichier : " + entry.Name() + "\n")
			writer.WriteString("  Taille     : " + strconv.FormatInt(info.Size(), 10) + " octets\n")
			writer.WriteString("  Lignes     : " + strconv.Itoa(nbLignes) + "\n")
			writer.WriteString("  Mots       : " + strconv.Itoa(nbMots) + "\n")
			writer.WriteString(fmt.Sprintf("  Moy. mots  : %.2f caractères\n", moyenne))
			writer.WriteString("\n")

			nbFichiers++
			totalLignes += nbLignes
			totalMots += nbMots
		}
	}

	writer.WriteString("--- Totaux ---\n")
	writer.WriteString("Nb fichiers : " + strconv.Itoa(nbFichiers) + "\n")
	writer.WriteString("Total lignes : " + strconv.Itoa(totalLignes) + "\n")
	writer.WriteString("Total mots  : " + strconv.Itoa(totalMots) + "\n")
	writer.Flush()

	fmt.Println("Rapport écrit dans", outPath)
}

func index(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nRépertoire à indexer (entrée = défaut) : ")
	scanner.Scan()
	dir := strings.TrimSpace(scanner.Text())
	if dir == "" {
		dir = config.BaseDir
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("Erreur : répertoire introuvable ou inaccessible.")
		return
	}

	outPath := config.OutDir + "/index.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création index.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	writer.WriteString("=== INDEX DES FICHIERS ===\n")
	writer.WriteString("Généré le : " + time.Now().Format("02/01/2006 15:04:05") + "\n\n")

	nbFichiers := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			path := dir + "/" + entry.Name()
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			writer.WriteString("Chemin : " + path + "\n")
			writer.WriteString("  Taille : " + strconv.FormatInt(info.Size(), 10) + " octets\n")
			writer.WriteString("  Date   : " + info.ModTime().Format("02/01/2006 15:04:05") + "\n\n")
			nbFichiers++
		}
	}
	writer.Flush()

	fmt.Printf("%d fichier(s) indexé(s) dans %s\n", nbFichiers, outPath)
}

func fusion(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nRépertoire à fusionner (entrée = défaut) : ")
	scanner.Scan()
	dir := strings.TrimSpace(scanner.Text())
	if dir == "" {
		dir = config.BaseDir
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("Erreur : répertoire introuvable ou inaccessible.")
		return
	}

	outPath := config.OutDir + "/merged.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier fusionné.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	nbFichiers := 0

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			path := dir + "/" + entry.Name()
			writer.WriteString("=== " + entry.Name() + " ===\n")

			file, err := os.Open(path)
			if err != nil {
				continue
			}

			fileScanner := bufio.NewScanner(file)
			for fileScanner.Scan() {
				writer.WriteString(fileScanner.Text() + "\n")
			}
			file.Close()

			writer.WriteString("\n")
			nbFichiers++
		}
	}
	writer.Flush()

	fmt.Printf("%d fichier(s) fusionné(s) dans %s\n", nbFichiers, outPath)
}

func choixA(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nChemin du fichier (entrée = défaut) : ")
	scanner.Scan()
	path := strings.TrimSpace(scanner.Text())
	if path == "" {
		path = config.DefaultFile
	}
	infoFichier(path)
	statsMots(path)
	compterLignesMotCle(path, scanner)
	filtrerLignes(path, scanner, config)
	filtrerLignesNot(path, scanner, config)
	head(path, scanner, config)
	tail(path, scanner, config)
}

func choixB(scanner *bufio.Scanner, config Config) {
	batch(scanner, config)
	rapport(scanner, config)
	index(scanner, config)
	fusion(scanner, config)
}