# Projet Go — FileOps / WebOps / ProcOps

## Description du travail effectué

C'est mon premier projet en Go. J'ai beaucoup consulté la documentation officielle de Go sur https://pkg.go.dev et cherché comment utiliser les différents packages de la librairie standard.

Le code est découpé en plusieurs fichiers pour que ce soit plus lisible et organisé. Au départ tout était dans `main.go` mais le fichier est devenu très gros donc j'ai séparé le code par fonctionnalité.

La seule dépendance externe est `goquery` pour parser le HTML des pages Wikipédia. Toutes les autres fonctionnalités utilisent uniquement la librairie standard de Go.

Les principales difficultés que j'ai rencontrées :

- La gestion des erreurs en Go est différente d'autres langages, il faut vérifier chaque erreur manuellement avec `if err != nil`.
- Comprendre comment passer le scanner entre les fonctions sans en créer un nouveau à chaque fois.
- Pour le scraping Wikipédia, ma première version faisait juste `http.Get(url)` et Wikipédia renvoyait une erreur 403. En cherchant j'ai compris que Wikipédia bloque les requêtes qui ne ressemblent pas à un vrai navigateur. J'ai donc ajouté un User-Agent dans les headers de la requête pour simuler un navigateur Chrome, ce qui a réglé le problème.
- Pour les processus, détecter l'OS avec `runtime.GOOS` et adapter les commandes selon si on est sur Windows ou macOS/Linux.
- Windows bloquait l'exécution du programme compilé à cause d'une politique de sécurité (Smart App Control). J'ai dû la désactiver pour pouvoir lancer le programme normalement.

## Niveau visé

16/20

## Prérequis

Pour faire tourner le projet il faut :

- Go installé sur la machine (version 1.24 minimum). On peut le télécharger sur https://go.dev/dl/
- Une connexion internet uniquement pour le choix C (téléchargement des pages Wikipédia)
- Le projet fonctionne sur Windows, macOS et Linux

## Installation et lancement

Une fois Go installé, ouvrir un terminal dans le dossier du projet et installer la seule dépendance externe :

```bash
go get github.com/PuerkitoBio/goquery
```

Ensuite pour lancer le programme :

```bash
go run .
```

Attention, il faut bien faire `go run .` avec le point et pas `go run main.go`, car le code est découpé en plusieurs fichiers.

On peut aussi préciser un fichier de config différent au lancement :

```bash
go run . --config config.json
```

Si on ne précise rien, le programme cherche `config.json` par défaut dans le dossier courant.

## Structure du projet

```
Projet golang/
├── main.go         → menu principal et point d'entrée du programme
├── config.go       → lecture du fichier de configuration
├── fileops.go      → toutes les opérations sur les fichiers
├── webops.go       → téléchargement et analyse des pages Wikipédia
├── procops.go      → gestion des processus système
├── secure.go       → verrouillage de fichiers et gestion des droits
├── config.txt      → ancien fichier de config (niveau 10)
├── config.json     → fichier de config actuel (niveau 16)
├── go.mod          → fichier de gestion des dépendances Go
├── go.sum          → fichier de vérification des dépendances
├── data/
│   ├── input.txt   → fichier texte d'exemple
│   └── input2.txt  → deuxième fichier texte d'exemple
└── out/            → tous les fichiers générés par le programme
```

## Fonctionnalités implémentées

### Niveau 10 — FileOps

Au démarrage le programme lit le fichier `config.txt` (migré vers `config.json` au niveau 16). Ce fichier contient les chemins par défaut utilisés dans tout le programme. Si le fichier est absent le programme utilise des valeurs par défaut codées en dur. La lecture se fait en deux étapes : d'abord on stocke toutes les clés dans une map, puis on remplit une struct à partir de cette map.

Le programme affiche ensuite un menu en boucle. Si l'utilisateur tape n'importe quoi d'autre qu'un choix valide, le programme lui demande de réessayer. Pour quitter on tape Q.

**Choix A — Analyse d'un fichier**

Quand on choisit A, le programme demande le chemin d'un fichier. Si on appuie sur entrée sans rien taper, il utilise le fichier par défaut indiqué dans la config. Le programme vérifie que le fichier existe et que c'est bien un fichier et pas un dossier.

Ensuite il enchaîne automatiquement toutes ces opérations :

- Il affiche les infos du fichier : son nom, sa taille en octets, sa date de dernière modification, et il compte le nombre de lignes en lisant le fichier ligne par ligne avec `bufio.Scanner`.

- Il calcule des stats sur les mots : il parcourt chaque mot de chaque ligne, ignore ceux qui sont uniquement des chiffres, et calcule la longueur moyenne des mots restants.

- Il demande un mot-clé et compte combien de lignes le contiennent avec `strings.Contains`.

- Il demande un mot-clé et écrit toutes les lignes qui le contiennent dans `out/filtered.txt`. Le fichier est créé avec `os.Create` et écrit avec `bufio.Writer`.

- Il demande un mot-clé et écrit toutes les lignes qui ne le contiennent pas dans `out/filtered_not.txt`. C'est la même chose mais avec un `!` devant le `strings.Contains`.

- Il demande un nombre N et écrit les N premières lignes dans `out/head.txt`. On s'arrête dès qu'on a lu N lignes.

- Il demande un nombre N et écrit les N dernières lignes dans `out/tail.txt`. Pour ça on lit d'abord toutes les lignes dans un slice, puis on calcule l'index de départ avec `len(lignes) - N`.

**Choix B — Analyse multi-fichiers**

Quand on choisit B, le programme demande un répertoire. Si on appuie sur entrée il utilise le dossier par défaut de la config. Il parcourt tous les fichiers `.txt` du dossier avec `os.ReadDir`.

- Le batch affiche dans le terminal un résumé pour chaque fichier : nombre de lignes, nombre de mots et longueur moyenne.

- Le rapport génère `out/report.txt` avec les mêmes infos mais plus détaillées, avec la date de génération du rapport et des totaux à la fin (nombre de fichiers, total des lignes, total des mots).

- L'index génère `out/index.txt` avec le chemin complet, la taille en octets et la date de modification de chaque fichier.

- La fusion lit tous les fichiers `.txt` et les colle les uns après les autres dans `out/merged.txt`. Chaque fichier est séparé par une ligne avec son nom.

### Niveau 12 — WebOps

Pour ce niveau il faut une connexion internet.

**Choix C — Wikipédia**

Quand on choisit C, le programme demande le nom d'un article Wikipédia, par exemple `Go_(langage)`. On peut aussi en donner plusieurs séparés par des virgules, par exemple `Go_(langage),Python_(langage)`, et le programme les traitera un par un.

Pour chaque article, le programme construit l'URL `https://fr.wikipedia.org/wiki/<article>` et fait une requête HTTP GET avec le package `net/http`. La première version renvoyait une erreur 403 car Wikipédia bloque les requêtes qui ne ressemblent pas à un vrai navigateur. J'ai ajouté un User-Agent dans les headers pour simuler un navigateur Chrome ce qui a réglé le problème.

Le HTML reçu est parsé avec la bibliothèque externe `goquery` qui fonctionne comme jQuery en JavaScript. On récupère uniquement le texte des balises `<p>` (les paragraphes) et on ignore les paragraphes vides. J'ai hésité avec Go-Wiki qui pouvait faire la même chose pour l'exercice mais si on devait pousser plus loin il vallait mieux choisir goquery

Le texte est écrit dans `out/wiki_<article>.txt`. Le programme affiche aussi des stats : nombre de paragraphes, nombre de mots et longueur moyenne, en réutilisant la même logique que pour les fichiers texte.

### Niveau 14 — ProcOps

**Choix D — ProcessOps**

Ce choix ouvre un sous-menu dédié à la gestion des processus. Le programme détecte automatiquement si on est sur Windows, macOS ou Linux avec `runtime.GOOS` et utilise les bonnes commandes selon l'OS. Pour revenir au menu principal on tape R.

- **1 - Lister les processus** : sur Windows on exécute `tasklist /FO CSV` avec le package `os/exec`, ce qui renvoie les processus au format CSV facile à parser. Sur macOS et Linux on utilise `ps -Ao pid,comm`. On affiche les 10 premiers processus avec leur nom et leur PID.

- **2 - Rechercher un processus** : le programme demande un mot-clé et affiche tous les processus dont le nom contient ce mot. La recherche est insensible à la casse grâce à `strings.ToLower`.

- **3 - Killer un processus** : le programme demande un PID. Il vérifie d'abord que c'est bien un nombre entier avec `strconv.Atoi`, sinon il affiche une erreur. Ensuite il cherche le nom du processus correspondant à ce PID dans la liste des processus. Si il ne trouve pas le PID il considère que le processus est déjà terminé et affiche un message d'erreur. Si tout est ok, il affiche un récapitulatif avec le nom et le PID et demande une confirmation `yes/no`. Si on confirme, sur Windows il exécute `taskkill /PID <pid> /T`, sur macOS et Linux `kill <pid>`. Les erreurs de droits insuffisants sont aussi détectées et affichées clairement.

### Niveau 16 — SecureOps

**Migration vers JSON**

J'ai remplacé le fichier `config.txt` par un `config.json`. Le nouveau fichier contient plus de clés qu'avant :

```json
{
  "default_file": "data/input.txt",
  "base_dir": "data",
  "out_dir": "out",
  "default_ext": ".txt",
  "wiki_lang": "fr",
  "process_top_n": 10
}
```

La lecture se fait avec le package `encoding/json` de la librairie standard. On utilise un `json.Decoder` pour décoder directement le fichier JSON dans la struct `Config`. Chaque champ de la struct a une annotation `json:"..."` pour faire le lien avec les clés du fichier JSON.

Le programme accepte un flag `--config` au lancement grâce au package `flag` :

```bash
go run . --config config.json
```

Si on ne met pas ce flag, il cherche `config.json` par défaut.

**Choix E — SecureOps**

Ce choix ouvre un sous-menu dédié à la sécurité des fichiers. Pour revenir au menu principal on tape R.

- **1 - Verrouiller un fichier** : crée un fichier `.lock` dans `out/`. Si le fichier est déjà verrouillé le programme le signale. L'action est enregistrée dans `out/audit.log`.

- **2 - Déverrouiller un fichier** : supprime le fichier `.lock` correspondant. Si le fichier n'est pas verrouillé le programme le signale. L'action est enregistrée dans `out/audit.log`.

- **3 - Rendre un fichier read-only** : change les permissions du fichier avec `os.Chmod` pour le passer en lecture seule. L'action est enregistrée dans `out/audit.log`.

- **4 - Vérifier les permissions** : affiche les permissions du fichier et affiche un avertissement WARN si le fichier est en lecture seule.

Toutes les actions sensibles (lock, unlock, read-only) sont journalisées automatiquement dans `out/audit.log` avec la date et l'heure.
