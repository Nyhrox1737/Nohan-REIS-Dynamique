package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// j'ai juste demandé a l'IA qu'elle me dise quand le serv se lance car j'avais un prob (le serv se lance 1 fois sur 2)
type Produit struct {
	ID          int
	Nom         string
	Prix        float64
	Image       string
	Reduction   bool
	Description string
}

var produits = []Produit{
	{1, "PALACE Pull à Capuche Unisexe Chasseur", 145, "/static/assets/img/products/16A.webp", false, "Sweat à capuche confortable et stylé."},
	{2, "PALACE Pull à Capuche Marine", 135, "/static/assets/img/products/21A.webp", true, "Pull en coton doux avec logo brodé."},
	{3, "PALACE Pull Crew Passepoil Noir", 125, "/static/assets/img/products/18A.webp", false, "Sweat noir classique avec finitions soignées."},
	{4, "PALACE Washed Terry 1/4 Placket Hoodie Mojito", 165, "/static/assets/img/products/19A.webp", true, "Sweat léger couleur mojito pour un look frais."},
	{5, "PALACE Pantalon Bossy Jean Stone", 125, "/static/assets/img/products/34A.webp", false, "Jean large coupe streetwear."},
	{6, "PALACE Pantalon Cargo Gore-Tex Noir", 110, "/static/assets/img/products/33A.webp", true, "Pantalon cargo imperméable et résistant."},
}

func generateFileName(filename string) string {
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s_%d%s", name, time.Now().Unix(), ext)
}

func saveUploadedFile(r *http.Request, formFieldName string) (string, error) {
	file, handler, err := r.FormFile(formFieldName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	uploadDir := "static/assets/img/products"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}

	filename := generateFileName(handler.Filename)
	filePath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return "/static/assets/img/products/" + filename, nil
}

func main() {
	listTemplate, errTemp := template.ParseGlob("./templates/*.html")
	if errTemp != nil {
		fmt.Println(errTemp.Error())
		os.Exit(1)
	}

	rootDoc, _ := os.Getwd()
	fileserver := http.FileServer(http.Dir(rootDoc + "/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileserver))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.String() != "/" {
			http.NotFound(w, r)
			return
		}
		listTemplate.ExecuteTemplate(w, "index", produits)
	})

	http.HandleFunc("/produit", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, _ := strconv.Atoi(idStr)

		var prod *Produit
		for _, p := range produits {
			if p.ID == id {
				prod = &p
				break
			}
		}

		if prod != nil {
			listTemplate.ExecuteTemplate(w, "details", prod)
		} else {
			http.NotFound(w, r)
		}
	})

	http.HandleFunc("/ajouter", func(w http.ResponseWriter, r *http.Request) {
		listTemplate.ExecuteTemplate(w, "add", nil)
	})

	http.HandleFunc("/ajouterForm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		nom := strings.TrimSpace(r.FormValue("nom"))
		if nom == "" {
			http.Error(w, "Le nom du produit est obligatoire", http.StatusBadRequest)
			return
		}

		prixStr := strings.TrimSpace(r.FormValue("prix"))
		prix, err := strconv.ParseFloat(prixStr, 64)
		if err != nil || prix <= 0 {
			http.Error(w, "Le prix doit être un nombre positif", http.StatusBadRequest)
			return
		}

		desc := strings.TrimSpace(r.FormValue("description"))
		if desc == "" {
			http.Error(w, "La description est obligatoire", http.StatusBadRequest)
			return
		}

		reduction := r.FormValue("reduction") == "on"

		imagePath := "/static/assets/img/products/hoodie5.jpg"
		if uploadedFile, _, err := r.FormFile("image"); err == nil {
			uploadedFile.Close()
			if savedPath, err := saveUploadedFile(r, "image"); err == nil {
				imagePath = savedPath
			}
		}

		nouveau := Produit{
			ID:          len(produits) + 1,
			Nom:         nom,
			Prix:        prix,
			Image:       imagePath,
			Reduction:   reduction,
			Description: desc,
		}

		produits = append(produits, nouveau)
		http.Redirect(w, r, "/produit?id="+strconv.Itoa(nouveau.ID), http.StatusSeeOther)
	})

	http.HandleFunc("/supprimer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		idStr := r.FormValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID invalide", http.StatusBadRequest)
			return
		}

		for i, p := range produits {
			if p.ID == id {
				if p.Image != "/static/assets/img/products/hoodie5.jpg" && p.Image != "" {
				}

				produits = append(produits[:i], produits[i+1:]...)
				break
			}
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Serveur lancé sur http://localhost:8000")
	http.ListenAndServe("localhost:8000", nil)
}
