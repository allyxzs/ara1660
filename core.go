package main

import (
	"encoding/json"
	"fmt"
	"math"
)

const portaPadrao = 16600
const versao = "1.0.0"

var demoInput = Input{A: 35, B: 58, C: 70}

type Input struct {
	A float64 `json:"age_years"`
	B float64 `json:"resting_hr_bpm"`
	C float64 `json:"effort_percent"`
}

type Result struct {
	Agente  string             `json:"agente"`
	Input   Input              `json:"input"`
	Metrics [3]float64         `json:"metrics"`
	Score   float64            `json:"score"`
	Verdict string             `json:"verdict"`
}

func clamp(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 100 {
		return 100
	}
	return x
}

func verdict(score float64) string {
	if score >= 70 {
		return "high"
	}
	if score >= 40 {
		return "mid"
	}
	return "low"
}

// analyze is the testable core of ARA 1660 Exercise Physiology Lab.
func analyze(in Input) (Result, error) {
	a, b, c := in.A, in.B, in.C
	for _, v := range []float64{a, b, c} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Result{}, fmt.Errorf("inputs must be finite numbers")
		}
	}
	if b <= 0 {
		return Result{}, fmt.Errorf("resting_hr_bpm must be positive")
	}
	metrics, score := compute(a, b, c)
	for i := range metrics {
		metrics[i] = math.Round(metrics[i]*10000) / 10000
	}
	score = math.Round(score*10000) / 10000
	return Result{Agente: "ara1660", Input: in, Metrics: metrics, Score: score, Verdict: verdict(score)}, nil
}

func compute(a, b, c float64) ([3]float64, float64) {
	mx := 208 - 0.7*a
	target := b + (mx-b)*c/100
	vo2 := 15.3 * mx / b
	return [3]float64{mx, target, vo2}, clamp(100 - math.Abs(c-70)*1.2)
}

func demoResult() Result {
	r, _ := analyze(demoInput)
	return r
}

func resultJSON(r Result) string {
	data, _ := json.MarshalIndent(r, "", "  ")
	return string(data)
}

var metricLabels = [3]string{"Estimated max HR (bpm)", "Target HR, Karvonen (bpm)", "VO2max intuition (ml/kg/min)"}
