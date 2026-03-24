package models

type DatosAPI struct {
	Gender   string       `json:"gender"`
	Dob      UserDOB      `json:"dob"`
	Location UserLocation `json:"location"`
}

type UserDOB struct {
	Age int `json:"age"`
}

type UserLocation struct {
	Country string `json:"country"`
}

type GenderDistribution struct {
	Male   int `json:"male"`
	Female int `json:"female"`
}

type DemographicSummary struct {
	TotalUsers         int                `json:"total_users"`
	GenderDistribution GenderDistribution `json:"gender_distribution"`
	AverageAge         float64            `json:"average_age"`
	TopCountries       []CountryCount     `json:"top_countries"`
}

type CountryCount struct {
	Country string `json:"country"`
	Count   int    `json:"count"`
}

type DatosAPIResponse struct {
	Results []DatosAPI `json:"results"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
