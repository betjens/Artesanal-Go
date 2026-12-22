package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// SaleRecord representa una transaccion individual con multiples atributos.
type SaleRecord struct {
	ID          int64
	Region      string
	ProductCode string
	AmountCents int64
}

// OLTPStore orienta el almacenamiento por filas completas: optimo para buscar o insertar una transaccion puntual por ID.
type OLTPStore struct {
	byID map[int64]SaleRecord
	rows []SaleRecord
}

// NewOLTPStore crea un almacen orientado a filas.
func NewOLTPStore() *OLTPStore {
	return &OLTPStore{byID: make(map[int64]SaleRecord)}
}

// Insert guarda la fila completa y actualiza su indice primario.
func (store *OLTPStore) Insert(record SaleRecord) {
	store.byID[record.ID] = record
	store.rows = append(store.rows, record)
}

// GetByID resuelve una consulta operacional puntual en O(1) esperado.
func (store *OLTPStore) GetByID(id int64) (SaleRecord, bool) {
	rec, ok := store.byID[id]
	return rec, ok
}

// RevenueByRegion escanea todas las filas completas aunque solo usa 2 de las 4 columnas.
func (store *OLTPStore) RevenueByRegion(region string) int64 {
	var sum int64
	for i := range store.rows {
		if store.rows[i].Region == region {
			sum += store.rows[i].AmountCents
		}
	}
	return sum
}

// ColumnarOLAP almacena cada columna por separado y codifica `Region` con un diccionario entero compacto,
// permitiendo escanear millones de valores leyendo solo las columnas necesarias y comparando enteros `uint16`.
type ColumnarOLAP struct {
	regionDict  map[string]uint16
	regionCodes []uint16
	amounts     []int64
}

// NewColumnarOLAP construye una proyeccion analitica columnar desde registros operacionales.
func NewColumnarOLAP(records []SaleRecord) *ColumnarOLAP {
	olap := &ColumnarOLAP{
		regionDict:  make(map[string]uint16),
		regionCodes: make([]uint16, len(records)),
		amounts:     make([]int64, len(records)),
	}
	var nextCode uint16 = 1
	for i, rec := range records {
		code, ok := olap.regionDict[rec.Region]
		if !ok {
			code = nextCode
			olap.regionDict[rec.Region] = code
			nextCode++
		}
		olap.regionCodes[i] = code
		olap.amounts[i] = rec.AmountCents
	}
	return olap
}

// RevenueByRegion escanea unicamente `regionCodes` y `amounts` sin tocar `ID` ni `ProductCode`.
func (olap *ColumnarOLAP) RevenueByRegion(region string) int64 {
	targetCode, ok := olap.regionDict[region]
	if !ok {
		return 0
	}
	var sum int64
	for i, code := range olap.regionCodes {
		if code == targetCode {
			sum += olap.amounts[i]
		}
	}
	return sum
}

// LatencyStats contrasta la media aritmetica con los percentiles reales (p50, p95, p99) segun DDIA Cap. 02.
type LatencyStats struct {
	Mean time.Duration
	P50  time.Duration
	P95  time.Duration
	P99  time.Duration
}

// SummarizeLatencies ordena una copia de la muestra y calcula media y percentiles nearest-rank.
func SummarizeLatencies(samples []time.Duration) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	sorted := append([]time.Duration(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var total time.Duration
	for _, s := range sorted {
		total += s
	}
	percentile := func(p float64) time.Duration {
		rank := int(math.Ceil(p*float64(len(sorted)))) - 1
		if rank < 0 {
			rank = 0
		}
		if rank >= len(sorted) {
			rank = len(sorted) - 1
		}
		return sorted[rank]
	}
	return LatencyStats{
		Mean: total / time.Duration(len(sorted)),
		P50:  percentile(0.50),
		P95:  percentile(0.95),
		P99:  percentile(0.99),
	}
}

func main() {
	rows := []SaleRecord{
		{ID: 1, Region: "EU", ProductCode: "GO-01", AmountCents: 1500},
		{ID: 2, Region: "US", ProductCode: "GO-02", AmountCents: 2000},
		{ID: 3, Region: "EU", ProductCode: "GO-03", AmountCents: 2500},
	}
	oltp := NewOLTPStore()
	for _, r := range rows {
		oltp.Insert(r)
	}
	olap := NewColumnarOLAP(rows)

	latencies := make([]time.Duration, 100)
	for i := 0; i < 99; i++ {
		latencies[i] = 10 * time.Millisecond
	}
	latencies[99] = 1000 * time.Millisecond // 1 outlier de cola larga
	stats := SummarizeLatencies(latencies)

	fmt.Printf("eu-oltp=%d eu-olap=%d p50=%s mean=%s p99=%s\n",
		oltp.RevenueByRegion("EU"), olap.RevenueByRegion("EU"), stats.P50, stats.Mean, stats.P99)
}
