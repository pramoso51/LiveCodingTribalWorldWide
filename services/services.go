package services

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"livecoding/models"
)

const baseURL = "https://randomuser.me/api/"
const maxResultsPerRequest = 5000

func FetchDatosAPI(results int) ([]models.DatosAPI, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	totalBatches := (results + maxResultsPerRequest - 1) / maxResultsPerRequest

	type batchResult struct {
		users []models.DatosAPI
		err   error
	}

	// Creo los canales segun el total de batches
	resultCh := make(chan batchResult, totalBatches)
	var wg sync.WaitGroup

	// Recorro Resultados
	remaining := results
	for i := 0; i < totalBatches; i++ {
		batchSize := min(remaining, maxResultsPerRequest)
		remaining -= batchSize

		wg.Add(1)
		go func(size int) {
			defer wg.Done()
			users, err := fetchBatch(client, size)
			resultCh <- batchResult{users: users, err: err}
		}(batchSize)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Arma todos los usuarios
	allUsers := make([]models.DatosAPI, 0, results)
	for result := range resultCh {
		if result.err != nil {
			return nil, result.err
		}
		allUsers = append(allUsers, result.users...)
	}

	// Asigno los resultados según el total solicitado, en caso de que se hayan traído más por el batch
	if len(allUsers) > results {
		allUsers = allUsers[:results]
	}

	return allUsers, nil
}

func fetchBatch(client *http.Client, results int) ([]models.DatosAPI, error) {
	// Construyo la URL con el parametro results
	url := fmt.Sprintf("%s?results=%d", baseURL, results)

	// Llamo al API para un lote de usuarios.
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Verifico Error
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error consultando API: %d", resp.StatusCode)
	}

	// Modelo Datos
	var datos models.DatosAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&datos); err != nil {
		return nil, err
	}

	return datos.Results, nil
}

func CountGender(users []models.DatosAPI) models.GenderDistribution {
	// Tomo la estructura para construir el resultado de GenderDistribution
	counts := models.GenderDistribution{}

	for _, u := range users {
		switch strings.ToLower(u.Gender) {
		case "male":
			counts.Male++
		case "female":
			counts.Female++
		}
	}

	return counts
}

func CalculateAverageAge(users []models.DatosAPI) float64 {
	if len(users) == 0 {
		return 0
	}

	totalAge := 0
	for _, user := range users {
		totalAge += user.Dob.Age
	}

	average := float64(totalAge) / float64(len(users))
	return math.Round(average*10) / 10
}

func TopCountries(users []models.DatosAPI) []models.CountryCount {
	countryMap := make(map[string]int)

	for _, user := range users {
		// Standarizo los strings para evitar problemas de espacios o mayúsculas
		country := strings.TrimSpace(user.Location.Country)
		if country == "" {
			continue
		}
		countryMap[country]++
	}

	// Convierto el mapa a un slice de CountryCount para ordenarlo
	countries := make([]models.CountryCount, 0, len(countryMap))
	for country, count := range countryMap {
		countries = append(countries, models.CountryCount{
			Country: country,
			Count:   count,
		})
	}

	// Ordeno por Count descendente y luego por Country alfabéticamente
	sort.Slice(countries, func(i, j int) bool {
		if countries[i].Count == countries[j].Count {
			return countries[i].Country < countries[j].Country
		}
		return countries[i].Count > countries[j].Count
	})

	if len(countries) > 3 {
		return countries[:3]
	}

	return countries
}
