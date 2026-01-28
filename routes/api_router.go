package routes

import (
		"encoding/csv"
		"encoding/json"
		"log"
		"net/http"
		"os"
		"strings"
)

func APIRouter() *http.ServeMux {

type Pokemon struct {
		ID string `json:"id"`
		Name string `json:"name"`
		Type1 string `json:"type1"`
		Type2 string `json:"type2"`
		Total string `json:"total"`
		HP string `json:"hp"`
		Attack string `json:"attack"`
		Defense   string `json:"defense"`
		SpAtk     string `json:"spAtk"`
		SpDef     string `json:"spDef"`
		Speed     string `json:"speed"`
		Generation string `json:"generation"`
		Legendary string `json:"legendary"`
}


		var pokedex []Pokemon
		file, err := os.Open("pokedex.csv")
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		
		reader := csv.NewReader(file)
		reader.FieldsPerRecord = 13
		records, err := reader.ReadAll()
		if err != nil {
			log.Fatal(err)
		}
		for i := 1; i< len(records); i++{
			if len(records[i]) == 13 {
				pokedex = append(pokedex, Pokemon{
					ID: strings.ToLower(records[i][0]),
					Name: strings.ToLower(records[i][1]),
					Type1: strings.ToLower(records[i][2]),
					Type2: strings.ToLower(records[i][3]),
					Total: strings.ToLower(records[i][4]),
					HP: strings.ToLower(records[i][5]),
					Attack: strings.ToLower(records[i][6]),
					Defense: strings.ToLower(records[i][7]),
					SpAtk: strings.ToLower(records[i][8]),
					SpDef: strings.ToLower(records[i][9]),
					Speed: strings.ToLower(records[i][10]),
					Generation: strings.ToLower(records[i][11]),
					Legendary: strings.ToLower(records[i][12]),
				})
			}
		}
	api := new(http.ServeMux)
	api.HandleFunc("/healthy", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
	})
	api.HandleFunc("/pokedex", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pokedex)
	})
	api.HandleFunc("/pokedex/name/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := strings.ToLower(r.PathValue("name"))
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		for _, pokemon := range pokedex {
			if pokemon.Name == name {
				json.NewEncoder(w).Encode(pokemon)
			}
		}
	})
	
	api.HandleFunc("/pokedex/id/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := strings.ToLower(r.PathValue("id"))
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		for _, pokemon := range pokedex {
			if pokemon.ID == id {
				json.NewEncoder(w).Encode(pokemon)
			}
		}
	})
	return api
}