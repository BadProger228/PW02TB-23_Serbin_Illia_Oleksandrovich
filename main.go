package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type FuelProperties struct {
	QValue float64
	Ash    float64
	Alpha  float64
	Moist  float64
}

type Result struct {
	EmissionCoal float64
	GrossCoal    float64
	EmissionOil  float64
	GrossOil     float64
	EmissionGas  float64
	GrossGas     float64
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/calculate", calculateHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {

	coal, _ := strconv.ParseFloat(r.FormValue("coal"), 64)
	oil, _ := strconv.ParseFloat(r.FormValue("oil"), 64)
	gas, _ := strconv.ParseFloat(r.FormValue("gas"), 64)

	coalProps := FuelProperties{20.47, 25.20, 0.8, 1.5}
	oilProps := FuelProperties{40.40, 0.15, 1.0, 0.0}
	gasProps := FuelProperties{0.0, 0.0, 0.0, 0.0}

	efficiency := 0.985

	emissionCoal := emissionRate(coalProps, efficiency)
	emissionOil := emissionRate(oilProps, efficiency)
	emissionGas := 0.0

	grossCoal := totalEmission(emissionCoal, coalProps.QValue, coal)
	grossOil := totalEmission(emissionOil, oilProps.QValue, oil)
	grossGas := totalEmission(emissionGas, gasProps.QValue, gas)

	result := Result{
		emissionCoal,
		grossCoal,
		emissionOil,
		grossOil,
		emissionGas,
		grossGas,
	}

	tmpl.Execute(w, result)
}

func totalEmission(rate float64, q float64, b float64) float64 {
	return (rate * q * b) / 1000000
}

func emissionRate(props FuelProperties, n float64) float64 {

	m := props.Moist

	return (1000000 / props.QValue) * props.Alpha * (props.Ash / (100 - m)) * (1 - n)
}
