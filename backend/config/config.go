package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"

	"github.com/joho/godotenv"
)

var configMu sync.RWMutex

// ============================================================================
// VARIABLES GLOBALES DE CONEXIÓN SSH Y RUTA DE LOGS
// ============================================================================
var (
	// SSHHost: Dirección IP o nombre de host del servidor Linux remoto
	SSHHost string = "127.0.0.1"

	// SSHPort: Puerto del servicio SSH (por defecto 22)
	SSHPort int = 22

	// SSHUser: Usuario con el que se autenticará en el servidor Linux
	SSHUser string = "root"

	// SSHPassword: Password del usuario (opcional si se usa llave SSH)
	SSHPassword string = ""

	// SSHKeyPath: Ruta del archivo de llave privada (ej: ~/.ssh/id_rsa o id_ed25519)
	SSHKeyPath string = ""

	// SSHKeyPassphrase: Clave de la llave privada si está cifrada
	SSHKeyPassphrase string = ""

	// RemoteLogPath: Ruta específica en el servidor Linux donde se ubican los archivos de logs
	RemoteLogPath string = "/var/log"

	// SSHMode: Modo de compatibilidad SSH ("standard" o "legacy" para protocolos antiguos como CT99)
	SSHMode string = "standard"

	// ServerPort: Puerto HTTP en el que correrá este backend en Go
	ServerPort string = ":8080"

	// ============================================================================
	// VARIABLES DE CONEXIÓN A POSTGRESQL
	// ============================================================================
	DBHost     string = "localhost"
	DBPort     int    = 5432
	DBUser     string = "postgres"
	DBPassword string = "postgres"
	DBName     string = "mitfv2_db"
	DBSSLMode  string = "disable"

	// ============================================================================
	// VARIABLES DE SEGURIDAD, SESIONES Y ALMACENAMIENTO PRIVADO (US-18..US-20)
	// ============================================================================
	AuthMasterUser        string = "admin"
	AuthMasterPassword    string = "MitfMaster2026!"
	AuthDefaultPassword   string = "Signa2026!"
	AuthExternalPassword  string = "Externo2026!"
	AuthSessionTTLHours   int    = 24
	AttachmentsStorageDir string = "./storage/attachments"
	AttachmentsMaxBytes   int64  = 50 * 1024 * 1024 // 50 MB por defecto
)

// LoadConfig carga las variables de entorno desde un archivo .env si existe,
// buscando en el directorio actual y directorios superiores.
func LoadConfig() {
	configMu.Lock()
	defer configMu.Unlock()

	envFiles := []string{".env", "../.env", "../../.env"}
	loaded := false
	for _, envFile := range envFiles {
		if err := godotenv.Load(envFile); err == nil {
			loaded = true
			break
		}
	}
	if !loaded {
		log.Println("[INFO] Archivo .env no encontrado o no cargable, utilizando variables de entorno o valores por defecto")
	}

	if val := os.Getenv("SSH_HOST"); val != "" {
		SSHHost = val
	}
	if val := os.Getenv("SSH_PORT"); val != "" {
		if p, err := strconv.Atoi(val); err == nil {
			SSHPort = p
		}
	}
	if val := os.Getenv("SSH_USER"); val != "" {
		SSHUser = val
	}
	if val := os.Getenv("SSH_PASSWORD"); val != "" {
		SSHPassword = val
	}
	if val := os.Getenv("SSH_KEY_PATH"); val != "" {
		SSHKeyPath = val
	}
	if val := os.Getenv("SSH_KEY_PASSPHRASE"); val != "" {
		SSHKeyPassphrase = val
	}
	if val := os.Getenv("REMOTE_LOG_PATH"); val != "" {
		RemoteLogPath = val
	}
	if val := os.Getenv("SSH_MODE"); val != "" {
		SSHMode = val
	}
	if val := os.Getenv("SERVER_PORT"); val != "" {
		ServerPort = val
	}

	// PostgreSQL
	if val := os.Getenv("DB_HOST"); val != "" {
		DBHost = val
	}
	if val := os.Getenv("DB_PORT"); val != "" {
		if p, err := strconv.Atoi(val); err == nil {
			DBPort = p
		}
	}
	if val := os.Getenv("DB_USER"); val != "" {
		DBUser = val
	}
	if val := os.Getenv("DB_PASSWORD"); val != "" {
		DBPassword = val
	}
	if val := os.Getenv("DB_NAME"); val != "" {
		DBName = val
	}
	if val := os.Getenv("DB_SSLMODE"); val != "" {
		DBSSLMode = val
	}

	// Seguridad, sesiones y almacenamiento privado de evidencias (US-18..US-20)
	masterPwdSource := "default"
	if val := os.Getenv("AUTH_MASTER_USER"); val != "" {
		AuthMasterUser = val
	}
	if val := os.Getenv("AUTH_MASTER_PASSWORD"); val != "" {
		AuthMasterPassword = val
		masterPwdSource = "env"
	}
	if val := os.Getenv("AUTH_DEFAULT_PASSWORD"); val != "" {
		AuthDefaultPassword = val
	}
	if val := os.Getenv("AUTH_EXTERNAL_PASSWORD"); val != "" {
		AuthExternalPassword = val
	}
	if val := os.Getenv("AUTH_SESSION_TTL_HOURS"); val != "" {
		if h, err := strconv.Atoi(val); err == nil && h > 0 {
			AuthSessionTTLHours = h
		}
	}
	if val := os.Getenv("ATTACHMENTS_STORAGE_DIR"); val != "" {
		AttachmentsStorageDir = val
	}
	if val := os.Getenv("ATTACHMENTS_MAX_BYTES"); val != "" {
		if b, err := strconv.ParseInt(val, 10, 64); err == nil && b > 0 {
			AttachmentsMaxBytes = b
		}
	}

	log.Printf("[CONFIG] Servidor SSH configurado: %s@%s:%d (Modo: %s) | Ruta remota de logs: %s", SSHUser, SSHHost, SSHPort, SSHMode, RemoteLogPath)
	log.Printf("[CONFIG] Base de datos PostgreSQL: %s@%s:%d/%s (sslmode=%s)", DBUser, DBHost, DBPort, DBName, DBSSLMode)
	log.Printf("[CONFIG] Autenticación RBAC: cuenta maestra=%s (origen clave=%s) | session_ttl=%dh", AuthMasterUser, masterPwdSource, AuthSessionTTLHours)
	log.Printf("[CONFIG] Evidencias privadas: dir=%s | max_bytes=%d", AttachmentsStorageDir, AttachmentsMaxBytes)
}

// GetDSN genera la cadena de conexión para PostgreSQL.
func GetDSN() string {
	configMu.RLock()
	defer configMu.RUnlock()

	if DBPassword != "" {
		return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", DBUser, DBPassword, DBHost, DBPort, DBName, DBSSLMode)
	}
	return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s", DBUser, DBHost, DBPort, DBName, DBSSLMode)
}

// UpdateSSHConfig actualiza dinámicamente las variables de configuración SSH en memoria.
func UpdateSSHConfig(host string, port int, user, password, keyPath, keyPass, remotePath, mode string) {
	configMu.Lock()
	defer configMu.Unlock()

	if host != "" {
		SSHHost = host
	}
	if port > 0 {
		SSHPort = port
	}
	if user != "" {
		SSHUser = user
	}
	SSHPassword = password
	SSHKeyPath = keyPath
	SSHKeyPassphrase = keyPass
	if remotePath != "" {
		RemoteLogPath = remotePath
	}
	if mode != "" {
		SSHMode = mode
	}

	log.Printf("[CONFIG] Configuración SSH actualizada en tiempo real: %s@%s:%d (Modo: %s) | Ruta: %s", SSHUser, SSHHost, SSHPort, SSHMode, RemoteLogPath)
}
