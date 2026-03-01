package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func statsMotsTexte(texte string) (int, float64) {
	nbMots := 0
	totalLongueur := 0
	mots := strings.Fields(texte)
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
	moyenne := 0.0
	if nbMots > 0 {
		moyenne = float64(totalLongueur) / float64(nbMots)
	}
	return nbMots, moyenne
}

func traiterArticleWiki(article string, config Config) {
	url := "https://fr.wikipedia.org/wiki/" + article
	fmt.Println("\nTéléchargement de :", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Erreur création requête :", err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Erreur lors du téléchargement :", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("Erreur HTTP :", resp.StatusCode)
		return
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		fmt.Println("Erreur parsing HTML :", err)
		return
	}

	var lignes []string
	doc.Find("p").Each(func(i int, s *goquery.Selection) {
		texte := strings.TrimSpace(s.Text())
		if texte != "" {
			lignes = append(lignes, texte)
		}
	})

	if len(lignes) == 0 {
		fmt.Println("Aucun contenu trouvé.")
		return
	}

	outPath := config.OutDir + "/wiki_" + article + ".txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Erreur création fichier de sortie.")
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	texteComplet := ""
	for _, ligne := range lignes {
		writer.WriteString(ligne + "\n\n")
		texteComplet += ligne + " "
	}
	writer.Flush()

	fmt.Println("Article écrit dans", outPath)

	nbMots, moyenne := statsMotsTexte(texteComplet)
	fmt.Println("--- Stats article ---")
	fmt.Println("Nb paragraphes :", len(lignes))
	fmt.Println("Nb mots        :", nbMots)
	fmt.Printf("Longueur moy.  : %.2f caractères\n", moyenne)
}

func choixC(scanner *bufio.Scanner, config Config) {
	fmt.Print("\nNom(s) d'article(s) Wikipédia, séparés par des virgules\n(ex: Go_(langage),Python_(langage)) : ")
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		fmt.Println("Nom d'article invalide.")
		return
	}

	articles := strings.Split(input, ",")
	for _, article := range articles {
		article = strings.TrimSpace(article)
		if article == "" {
			continue
		}
		traiterArticleWiki(article, config)
	}
}