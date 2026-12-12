package services

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mitfv2/internal/parser"
)

// TestCT99EndToEndPerformanceSLA valida los tiempos reales de lectura SSH comprimida, parseo + SHA-256,
// diagnóstico de los 5 casos, consultas filtradas y caché compartida con coalescing sobre el gesys_ct99.log
// real del servidor configurado en backend/.env.
func TestCT99EndToEndPerformanceSLA(t *testing.T) {
	// 1. Lectura real desde el servidor SSH (gzip -1)
	tRead := time.Now()
	origin, content := loadRealCT99LogFromEnv(t)
	readDur := time.Since(tRead)

	// 2. Parseo completo + SHA-256 (< 1.5 s)
	tParse := time.Now()
	records, meta, alarmCounts, err := parser.ParseCT99WithMeta(content, "gesys_ct99.log", 0)
	parseDur := time.Since(tParse)
	if err != nil {
		t.Fatalf("Error parseando %s: %v", origin, err)
	}
	if parseDur > 1500*time.Millisecond {
		t.Errorf("SLA de parseo excedido: %v (límite 1.5s)", parseDur)
	}

	// 3. Motor de diagnóstico de los 5 casos (< 1.0 s)
	tDiag := time.Now()
	_ = AnalyzeCT99DiagnosticsFromRecords(records, meta, alarmCounts, DefaultCTDiagnosticThresholds())
	diagDur := time.Since(tDiag)
	if diagDur > 1000*time.Millisecond {
		t.Errorf("SLA de diagnóstico excedido: %v (límite 1.0s)", diagDur)
	}

	totalCold := readDur + parseDur + diagDur
	if totalCold > 5*time.Second {
		t.Errorf("SLA total en frío excedido: %v (límite 5s)", totalCold)
	}

	// 4. Consultas filtradas combinadas + paginación (< 50 ms por consulta)
	queries := []parser.FilterOptions{
		{AlarmCategory: "CRITICAL", Page: 1, Limit: 50},
		{ErmesCode: "260134640,260134642", Host: "tgp", Page: 1, Limit: 100},
		{Search: "clutch", AlarmCategory: "WARNING", Page: 1, Limit: 50},
	}
	var maxQueryDur time.Duration
	for idx, q := range queries {
		tq := time.Now()
		filtered := parser.ApplyFilters(records, q)
		_, _ = parser.PaginateRecords(filtered, q.Page, q.Limit)
		d := time.Since(tq)
		if d > maxQueryDur {
			maxQueryDur = d
		}
		if d > 50*time.Millisecond {
			t.Errorf("SLA consulta #%d excedido: %v (límite 50ms)", idx, d)
		}
	}

	// 5. Caché compartida + coalescing concurrente (20 goroutines simultáneas -> 1 sola carga, HIT < 5 ms)
	cache := NewSharedLogCache(30*time.Second, 16)
	var loadCalls int32
	var wg sync.WaitGroup
	const concurrency = 20
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			entry, _, loadErr := cache.GetOrLoadParsed("ct99:gesys_ct99.log:0", false, func(_ *CachedParsedLog) (*CachedParsedLog, error) {
				atomic.AddInt32(&loadCalls, 1)
				time.Sleep(10 * time.Millisecond)
				return &CachedParsedLog{
					Records:      records,
					FileMeta:     meta,
					AlarmSummary: alarmCounts,
					RawSizeBytes: len(content),
				}, nil
			})
			if loadErr != nil || entry == nil || len(entry.Records) != len(records) {
				t.Errorf("Coalescing devolvió resultado inválido: err=%v", loadErr)
			}
		}()
	}
	wg.Wait()

	if atomic.LoadInt32(&loadCalls) != 1 {
		t.Errorf("Coalescing esperado=1 carga para %d goroutines, obtenido=%d", concurrency, loadCalls)
	}

	tHit := time.Now()
	hitEntry, isHit, err := cache.GetOrLoadParsed("ct99:gesys_ct99.log:0", false, func(_ *CachedParsedLog) (*CachedParsedLog, error) {
		t.Errorf("No debía ejecutarse el loader en cache HIT")
		return nil, nil
	})
	hitDur := time.Since(tHit)
	if err != nil || !isHit || hitEntry == nil || hitDur > 5*time.Millisecond {
		t.Errorf("Cache HIT inválido: isHit=%v dur=%v err=%v", isHit, hitDur, err)
	}

	t.Logf("SLA Real PASS [%s] | bytes=%d | registros=%d | sshRead=%v | parse+SHA256=%v | diag=%v | totalFrio=%v | maxQuery=%v | cacheHIT=%v",
		origin, len(content), len(records), readDur, parseDur, diagDur, totalCold, maxQueryDur, hitDur)
}

func BenchmarkCT99ParseRealLog(b *testing.B) {
	_, content := loadRealCT99LogFromEnv(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, err := parser.ParseCT99WithMeta(content, "gesys_ct99.log", 0)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCT99AnalyzeDiagnosticsRealLog(b *testing.B) {
	_, content := loadRealCT99LogFromEnv(b)
	records, meta, counts, err := parser.ParseCT99WithMeta(content, "gesys_ct99.log", 0)
	if err != nil {
		b.Fatal(err)
	}
	th := DefaultCTDiagnosticThresholds()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = AnalyzeCT99DiagnosticsFromRecords(records, meta, counts, th)
	}
}

func BenchmarkCT99FilterAndPaginateRealLog(b *testing.B) {
	_, content := loadRealCT99LogFromEnv(b)
	records, _, _, err := parser.ParseCT99WithMeta(content, "gesys_ct99.log", 0)
	if err != nil {
		b.Fatal(err)
	}
	opts := parser.FilterOptions{
		ErmesCode: "260134640,260134642",
		Host:      "tgp",
		Page:      1,
		Limit:     100,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filtered := parser.ApplyFilters(records, opts)
		_, _ = parser.PaginateRecords(filtered, opts.Page, opts.Limit)
	}
}
