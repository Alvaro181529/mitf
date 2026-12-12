package services

import (
	"fmt"
	"sync"
	"time"

	"mitfv2/internal/parser"
)

// CachedParsedLog almacena en memoria un archivo de log ya parseado junto a su trazabilidad SHA-256 (US-16).
type CachedParsedLog struct {
	Records           []parser.GELogRecord
	FileMeta          parser.FileTraceMeta
	AlarmSummary      parser.AlarmCategoryCounts
	MRIStats          *parser.MRILogStats
	RawSizeBytes      int
	RemoteFingerprint string
	LoadedAt          time.Time
	ExpiresAt         time.Time
}

// CachedDiagnosticEntry almacena un reporte diagnóstico CT99 precalculado para respuestas instantáneas (US-16).
type CachedDiagnosticEntry struct {
	Report    *CTDiagnosticReport
	ExpiresAt time.Time
}

type inflightCall struct {
	done chan struct{}
	val  *CachedParsedLog
	err  error
}

// SharedLogCache provee caché compartida thread-safe entre /api/logs y /api/v1/ct/diagnostics/*
// con coalescing de peticiones concurrentes (singleflight) para evitar descargas SSH duplicadas.
type SharedLogCache struct {
	mu           sync.RWMutex
	parsedLogs   map[string]*CachedParsedLog
	diagnostics  map[string]*CachedDiagnosticEntry
	ttl          time.Duration
	maxEntries   int
	inflightMu   sync.Mutex
	inflight     map[string]*inflightCall
}

var (
	globalLogCache     *SharedLogCache
	globalLogCacheOnce sync.Once
)

// DefaultSharedLogCache retorna la instancia singleton compartida por los handlers HTTP.
func DefaultSharedLogCache() *SharedLogCache {
	globalLogCacheOnce.Do(func() {
		globalLogCache = NewSharedLogCache(60*time.Second, 32)
	})
	return globalLogCache
}

// NewSharedLogCache crea una instancia aislada de caché (útil para pruebas unitarias y SLA US-16).
func NewSharedLogCache(ttl time.Duration, maxEntries int) *SharedLogCache {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	if maxEntries <= 0 {
		maxEntries = 32
	}
	return &SharedLogCache{
		parsedLogs:  make(map[string]*CachedParsedLog),
		diagnostics: make(map[string]*CachedDiagnosticEntry),
		ttl:         ttl,
		maxEntries:  maxEntries,
		inflight:    make(map[string]*inflightCall),
	}
}

// BuildLogCacheKey genera una clave estable por servidor remoto, archivo y límite de líneas.
func BuildLogCacheKey(host string, port int, remotePath, filename string, lines int) string {
	return fmt.Sprintf("%s:%d:%s:%s:%d", host, port, remotePath, filename, lines)
}

// BuildDiagnosticCacheKey genera una clave por SHA-256 de archivo + umbrales exactos de correlación.
func BuildDiagnosticCacheKey(logKey, sha256 string, th CTDiagnosticThresholds) string {
	return fmt.Sprintf("%s|%s|%d:%d:%d:%d:%d:%d:%d",
		logKey, sha256,
		th.CollimatorWindowSeconds,
		th.ImageReservationWindowSeconds,
		th.PDUJediWindowSeconds,
		th.ClutchRecurrenceMinCount,
		th.OperatorStopWindowSeconds,
		th.ClutchStudyWindowSeconds,
		th.TopRawCodesLimit,
	)
}

// GetParsed retorna una entrada válida si no ha expirado.
func (c *SharedLogCache) GetParsed(key string) (*CachedParsedLog, bool) {
	c.mu.RLock()
	entry, ok := c.parsedLogs[key]
	c.mu.RUnlock()
	if !ok || entry == nil {
		return nil, false
	}
	if time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry, true
}

// GetParsedStale retorna incluso una entrada expirada para revalidación liviana por fingerprint (mtime:size).
func (c *SharedLogCache) GetParsedStale(key string) (*CachedParsedLog, bool) {
	c.mu.RLock()
	entry, ok := c.parsedLogs[key]
	c.mu.RUnlock()
	if !ok || entry == nil {
		return nil, false
	}
	return entry, true
}

// RefreshTTL renueva la vigencia de una entrada existente cuando el fingerprint remoto no cambió.
func (c *SharedLogCache) RefreshTTL(key string) {
	c.mu.Lock()
	if entry, ok := c.parsedLogs[key]; ok && entry != nil {
		entry.ExpiresAt = time.Now().Add(c.ttl)
	}
	c.mu.Unlock()
}

// SetParsed guarda un archivo parseado aplicando política simple de evicción por antigüedad.
func (c *SharedLogCache) SetParsed(key string, entry *CachedParsedLog) {
	if entry == nil {
		return
	}
	now := time.Now()
	entry.LoadedAt = now
	entry.ExpiresAt = now.Add(c.ttl)

	c.mu.Lock()
	if len(c.parsedLogs) >= c.maxEntries {
		var oldestKey string
		var oldestTime time.Time
		for k, v := range c.parsedLogs {
			if oldestKey == "" || v.LoadedAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.LoadedAt
			}
		}
		if oldestKey != "" && oldestKey != key {
			delete(c.parsedLogs, oldestKey)
		}
	}
	c.parsedLogs[key] = entry
	c.mu.Unlock()
}

// GetOrLoadParsed obtiene desde caché o ejecuta loader una sola vez para peticiones concurrentes sobre la misma clave.
// Retorna (entry, cacheHit, error).
func (c *SharedLogCache) GetOrLoadParsed(
	key string,
	forceRefresh bool,
	loader func(stale *CachedParsedLog) (*CachedParsedLog, error),
) (*CachedParsedLog, bool, error) {
	if !forceRefresh {
		if hit, ok := c.GetParsed(key); ok {
			return hit, true, nil
		}
	}

	c.inflightMu.Lock()
	if call, running := c.inflight[key]; running {
		c.inflightMu.Unlock()
		<-call.done
		return call.val, call.err == nil, call.err
	}
	call := &inflightCall{done: make(chan struct{})}
	c.inflight[key] = call
	c.inflightMu.Unlock()

	defer func() {
		close(call.done)
		c.inflightMu.Lock()
		delete(c.inflight, key)
		c.inflightMu.Unlock()
	}()

	var stale *CachedParsedLog
	if !forceRefresh {
		stale, _ = c.GetParsedStale(key)
	}

	entry, err := loader(stale)
	if err != nil {
		call.err = err
		return nil, false, err
	}

	c.SetParsed(key, entry)
	call.val = entry
	return entry, false, nil
}

// GetDiagnostic recupera un reporte CT99 precalculado si sigue vigente.
func (c *SharedLogCache) GetDiagnostic(diagKey string) (*CTDiagnosticReport, bool) {
	c.mu.RLock()
	entry, ok := c.diagnostics[diagKey]
	c.mu.RUnlock()
	if !ok || entry == nil || entry.Report == nil || time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry.Report, true
}

// SetDiagnostic guarda un reporte diagnóstico CT99 en caché.
func (c *SharedLogCache) SetDiagnostic(diagKey string, report *CTDiagnosticReport) {
	if report == nil {
		return
	}
	c.mu.Lock()
	if len(c.diagnostics) >= c.maxEntries*2 {
		now := time.Now()
		for k, v := range c.diagnostics {
			if now.After(v.ExpiresAt) {
				delete(c.diagnostics, k)
			}
		}
		if len(c.diagnostics) >= c.maxEntries*2 {
			for k := range c.diagnostics {
				delete(c.diagnostics, k)
				break
			}
		}
	}
	c.diagnostics[diagKey] = &CachedDiagnosticEntry{
		Report:    report,
		ExpiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
}

// Invalidate limpia entradas específicas o toda la caché.
func (c *SharedLogCache) Invalidate(key string) {
	c.mu.Lock()
	if key == "" {
		c.parsedLogs = make(map[string]*CachedParsedLog)
		c.diagnostics = make(map[string]*CachedDiagnosticEntry)
	} else {
		delete(c.parsedLogs, key)
	}
	c.mu.Unlock()
}
