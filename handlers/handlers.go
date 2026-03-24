package handlers

import (
	"livecoding/helpers"
	"livecoding/models"
	"livecoding/services"
	"net/http"
	"strconv"
)

func GetDatos(w http.ResponseWriter, r *http.Request) {
	// Valido el parametro que viene en la URL
	results := 1000
	if raw := r.URL.Query().Get("results"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "El parámetro results debe ser numérico")
			return
		}
		results = parsed
	}

	// Valido Rango de Numeros
	if results < 1000 || results > 15000 {
		helpers.WriteError(w, http.StatusBadRequest, "El parámetro results debe estar entre 1000 y 15000")
		return
	}

	// Llamo al API
	users, err := services.FetchDatosAPI(results)
	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, "Error al obtener datos")
		return
	}

	// Tomo el resultado pegado al modelo
	// Total de Usuario que trae de FetchDatosAPI
	// GenderDistribution que se obtiene de la funcion CountGender según los usuarios
	summary := models.DemographicSummary{
		TotalUsers:         len(users),
		GenderDistribution: services.CountGender(users),
		AverageAge:         services.CalculateAverageAge(users),
		TopCountries:       services.TopCountries(users),
	}

	helpers.WriteJSON(w, http.StatusOK, summary)
}
