package main

// Metrics is a service nothing in initMux needs.
type Metrics struct{}

func NewMetrics() *Metrics { return &Metrics{} }
