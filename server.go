package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)
//asdasdasdasdasd
// Contador de requisições /ping
var pingCounter = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "ping_request_count",
		Help: "Número de requisições tratadas pelo handler /ping",
	},
)

// Histograma para medir a duração das requisições /ping
var pingDuration = prometheus.NewHistogram(
	prometheus.HistogramOpts{
		Name:    "ping_request_duration_seconds",
		Help:    "Duração das requisições para o handler /ping",
		Buckets: prometheus.DefBuckets, // buckets padrão: [0.005, 0.01, ..., 10]
	},
)

func ping(w http.ResponseWriter, req *http.Request) {
	// Inicia o timer para medir a latência
	timer := prometheus.NewTimer(pingDuration)
	defer timer.ObserveDuration() // Registra a duração ao final do handler

	// Simula processamento (pode remover)
	time.Sleep(100 * time.Millisecond)

	// Lógica do handler
	pingCounter.Inc()
	fmt.Fprintf(w, "pong")
}

func main() {
	// Registra as métricas
	prometheus.MustRegister(pingCounter)
	prometheus.MustRegister(pingDuration)

	// Define as rotas
	http.HandleFunc("/ping", ping)
	http.Handle("/metrics", promhttp.Handler())

	// Inicia o servidor
	fmt.Println("Servidor rodando em http://localhost:8090")
	http.ListenAndServe(":8090", nil)
}