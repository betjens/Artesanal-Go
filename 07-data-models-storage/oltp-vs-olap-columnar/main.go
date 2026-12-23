// ES: Paquete main que compara almacenamiento por filas (OLTP) frente a layout columnar con diccionario (OLAP) y percentiles de latencia.
// EN: Package main comparing row-oriented storage (OLTP) against dictionary-encoded columnar layout (OLAP) and latency percentiles.
package main

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// ES: SaleRecord representa una transaccion de venta individual con multiples atributos.
// EN: SaleRecord represents an individual sales transaction with multiple attributes.
type SaleRecord struct {
	ID          int64
	Region      string
	ProductCode string
	AmountCents int64
}

// ES: OLTPStore orienta el almacenamiento por filas completas, optimo para buscar o insertar una transaccion puntual por ID.
// EN: OLTPStore organizes storage by full rows, optimal for point lookups or single-transaction inserts by ID.
type OLTPStore struct {
	byID map[int64]SaleRecord
	rows []SaleRecord
}

// ES: NewOLTPStore crea un almacen operacional orientado a filas vacio.
// EN: NewOLTPStore creates an empty row-oriented operational store.
func NewOLTPStore() *OLTPStore {
	return &OLTPStore{byID: make(map[int64]SaleRecord)}
}

// ES: Insert guarda la fila completa y actualiza su indice primario por ID.
// EN: Insert stores the complete row and updates its primary ID index.
func (store *OLTPStore) Insert(record SaleRecord) {
	store.byID[record.ID] = record
	store.rows = append(store.rows, record)
}

// ES: GetByID resuelve una consulta operacional puntual en tiempo O(1) esperado.
// EN: GetByID resolves an operational point query in expected O(1) time.
func (store *OLTPStore) GetByID(id int64) (SaleRecord, bool) {
	rec, ok := store.byID[id]
	return rec, ok
}

// ES: RevenueByRegion escanea todas las filas completas aunque solo necesita leer 2 de las 4 columnas.
// EN: RevenueByRegion scans all full rows even though it only needs to read 2 out of the 4 columns.
func (store *OLTPStore) RevenueByRegion(region string) int64 {
	var sum int64
	for i := range store.rows {
		if store.rows[i].Region == region {
			sum += store.rows[i].AmountCents
		}
	}
	return sum
}

// ES: ColumnarOLAP almacena cada columna por separado y codifica Region mediante un diccionario entero compacto uint16.
// EN: ColumnarOLAP stores each column separately and encodes Region using a compact uint16 integer dictionary.
type ColumnarOLAP struct {
	regionDict  map[string]uint16
	regionCodes []uint16
	amounts     []int64
}

// ES: NewColumnarOLAP construye una proyeccion analitica columnar a partir de registros operacionales.
// EN: NewColumnarOLAP builds a columnar analytical projection from operational records.
func NewColumnarOLAP(records []SaleRecord) *ColumnarOLAP {
	// ES: Reservamos vectores contiguos independientes para los codigos de region y los montos.
	// EN: Allocate separate contiguous vectors for region codes and amounts.
	olap := &ColumnarOLAP{
		regionDict:  make(map[string]uint16),
		regionCodes: make([]uint16, len(records)),
		amounts:     make([]int64, len(records)),
	}
	// ES: Codificamos cada region en el diccionario compacto y poblamos cada vector columnar.
	// EN: Dictionary-encode each region and populate each columnar vector.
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

// ES: RevenueByRegion escanea unicamente los vectores regionCodes y amounts sin cargar ID ni ProductCode.
// EN: RevenueByRegion scans only the regionCodes and amounts vectors without loading ID or ProductCode.
func (olap *ColumnarOLAP) RevenueByRegion(region string) int64 {
	// ES: Traducimos la region buscada a su codigo uint16 antes de recorrer el vector numerico.
	// EN: Translate the queried region into its uint16 code before scanning the numeric vector.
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

// ES: LatencyStats contrasta la media aritmetica con los percentiles reales de cola (p50, p95, p99).
// EN: LatencyStats contrasts the arithmetic mean against true tail percentiles (p50, p95, p99).
type LatencyStats struct {
	Mean time.Duration
	P50  time.Duration
	P95  time.Duration
	P99  time.Duration
}

// ES: SummarizeLatencies ordena una copia de la muestra y calcula la media junto con percentiles nearest-rank.
// EN: SummarizeLatencies sorts a copy of the sample and computes the mean alongside nearest-rank percentiles.
func SummarizeLatencies(samples []time.Duration) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	// ES: Copiamos y ordenamos las muestras para no mutar el slice del llamador.
	// EN: Copy and sort the samples to avoid mutating the caller's slice.
	sorted := append([]time.Duration(nil), samples...)
	slices.Sort(sorted)

	// ES: Acumulamos el tiempo total para obtener la media aritmetica.
	// EN: Accumulate total duration to obtain the arithmetic mean.
	var total time.Duration
	for _, s := range sorted {
		total += s
	}
	// ES: Definimos el calculo nearest-rank para extraer p50, p95 y p99.
	// EN: Define the nearest-rank calculation to extract p50, p95, and p99.
	percentile := func(p float64) time.Duration {
		rank := max(int(math.Ceil(p*float64(len(sorted))))-1, 0)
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

// ES: main compara ingresos agregados en OLTP vs OLAP y muestra el efecto de un outlier en los percentiles de latencia.
// EN: main compares aggregated revenue in OLTP vs OLAP and shows the effect of an outlier on latency percentiles.
func main() {
	// ES: Cargamos las mismas ventas en el almacen por filas y en la proyeccion columnar.
	// EN: Load the exact same sales into the row store and the columnar projection.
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

	// ES: Simulamos 99 peticiones rapidas y 1 outlier de cola larga de 1000ms.
	// EN: Simulate 99 fast requests and 1 long-tail outlier of 1000ms.
	latencies := make([]time.Duration, 100)
	for i := range 99 {
		latencies[i] = 10 * time.Millisecond
	}
	latencies[99] = 1000 * time.Millisecond
	stats := SummarizeLatencies(latencies)

	fmt.Printf("eu-oltp=%d eu-olap=%d p50=%s mean=%s p99=%s\n",
		oltp.RevenueByRegion("EU"), olap.RevenueByRegion("EU"), stats.P50, stats.Mean, stats.P99)
}
