package sshclient

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mitfv2/config"

	"golang.org/x/crypto/ssh"
)

// ServerTarget contiene los parámetros de conexión SSH y ruta remota de un servidor específico.
type ServerTarget struct {
	SSHHost          string
	SSHPort          int
	SSHUser          string
	SSHPassword      string
	SSHKeyPath       string
	SSHKeyPassphrase string
	RemoteLogPath    string
	SSHMode          string // "standard" o "legacy" para protocolos antiguos
}

// LogFileInfo representa la metadata básica de un archivo de log remoto.
type LogFileInfo struct {
	Name     string `json:"name"`
	FullPath string `json:"full_path"`
	Size     string `json:"size"`
	ModTime  string `json:"mod_time"`
}

// DirectoryEntry representa un elemento listado (archivo o carpeta) en el servidor Linux.
type DirectoryEntry struct {
	Name        string `json:"name"`
	FullPath    string `json:"full_path"`
	Permissions string `json:"permissions"`
	Owner       string `json:"owner"`
	Group       string `json:"group"`
	Size        string `json:"size"`
	ModTime     string `json:"mod_time"`
	IsDir       bool   `json:"is_dir"`
}

// DirectoryListing contiene el resultado de listar una ruta remota (como ls -lah).
type DirectoryListing struct {
	RemotePath string           `json:"remote_path"`
	TotalItems int              `json:"total_items"`
	RawOutput  string           `json:"raw_output"`
	Entries    []DirectoryEntry `json:"entries"`
}

// SSHClient gestiona la conectividad SSH con el servidor Linux remoto.
type SSHClient struct {
	target *ServerTarget
	mode   string // "standard" o "legacy"
}

// NewSSHClient crea una nueva instancia del cliente SSH utilizando la configuración global en config.
func NewSSHClient() *SSHClient {
	return &SSHClient{target: nil, mode: config.SSHMode}
}

// NewSSHClientForTarget crea una instancia del cliente SSH apuntando a un servidor específico.
func NewSSHClientForTarget(target ServerTarget) *SSHClient {
	m := target.SSHMode
	if m == "" {
		m = config.SSHMode
	}
	return &SSHClient{target: &target, mode: m}
}

// SetMode define el modo de conexión SSH ("standard" o "legacy").
func (c *SSHClient) SetMode(mode string) {
	if c != nil {
		c.mode = mode
		if c.target != nil {
			c.target.SSHMode = mode
		}
	}
}

// GetMode retorna el modo actual de conexión ("standard" o "legacy").
func (c *SSHClient) GetMode() string {
	if c != nil && c.mode != "" {
		return c.mode
	}
	if c != nil && c.target != nil && c.target.SSHMode != "" {
		return c.target.SSHMode
	}
	if config.SSHMode != "" {
		return config.SSHMode
	}
	return "standard"
}

// GetTarget retorna los parámetros de conexión efectivos del cliente.
func (c *SSHClient) GetTarget() ServerTarget {
	if c != nil && c.target != nil {
		return *c.target
	}
	return ServerTarget{
		SSHHost:          config.SSHHost,
		SSHPort:          config.SSHPort,
		SSHUser:          config.SSHUser,
		SSHPassword:      config.SSHPassword,
		SSHKeyPath:       config.SSHKeyPath,
		SSHKeyPassphrase: config.SSHKeyPassphrase,
		RemoteLogPath:    config.RemoteLogPath,
		SSHMode:          config.SSHMode,
	}
}

// getAuthMethods genera los métodos de autenticación basados en el objetivo actual.
func (c *SSHClient) getAuthMethods() ([]ssh.AuthMethod, error) {
	t := c.GetTarget()
	var authMethods []ssh.AuthMethod

	// 1. Autenticación con Llave Privada
	if t.SSHKeyPath != "" {
		keyBytes, err := os.ReadFile(t.SSHKeyPath)
		if err != nil {
			return nil, fmt.Errorf("error al leer la llave privada en %s: %w", t.SSHKeyPath, err)
		}

		var signer ssh.Signer
		if t.SSHKeyPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(t.SSHKeyPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}
		if err != nil {
			return nil, fmt.Errorf("error al procesar llave privada: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	// 2. Autenticación con Contraseña
	if t.SSHPassword != "" {
		authMethods = append(authMethods, ssh.Password(t.SSHPassword))
	}

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("no se configuraron credenciales SSH (SSH_PASSWORD o SSH_KEY_PATH)")
	}

	return authMethods, nil
}

// buildLegacyConfig genera la configuración SSH optimizada para tomógrafos antiguos y servidores con protocolos legacy.
func buildLegacyConfig(user string, authMethods []ssh.AuthMethod) *ssh.ClientConfig {
	return &ssh.ClientConfig{
		User:            user,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
		HostKeyAlgorithms: []string{
			ssh.KeyAlgoRSASHA512,
			ssh.KeyAlgoRSASHA256,
			ssh.KeyAlgoRSA,
			ssh.KeyAlgoED25519,
			ssh.KeyAlgoECDSA256,
		},
		Config: ssh.Config{
			KeyExchanges: []string{
				"diffie-hellman-group-exchange-sha256",
				"diffie-hellman-group-exchange-sha1",
				"diffie-hellman-group14-sha1",
				"diffie-hellman-group1-sha1",
			},
			Ciphers: []string{
				"aes128-cbc",
				"3des-cbc",
				"blowfish-cbc",
				"aes128-ctr",
				"aes192-ctr",
				"aes256-ctr",
			},
			MACs: []string{
				"hmac-sha1",
				"hmac-md5",
				"hmac-ripemd160",
			},
		},
	}
}

// connect establece una nueva conexión con el servidor Linux.
func (c *SSHClient) connect() (*ssh.Client, error) {
	t := c.GetTarget()
	authMethods, err := c.getAuthMethods()
	if err != nil {
		return nil, err
	}

	sshConfig := &ssh.ClientConfig{
		User:            t.SSHUser,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	mode := c.GetMode()
	if c.mode == "legacy" || mode == "legacy" || strings.ToLower(mode) == "legacy" {
		sshConfig.HostKeyAlgorithms = []string{
			ssh.KeyAlgoRSASHA512,
			ssh.KeyAlgoRSASHA256,
			ssh.KeyAlgoRSA,
			ssh.KeyAlgoED25519,
			ssh.KeyAlgoECDSA256,
		}
		sshConfig.Config = ssh.Config{
			KeyExchanges: []string{
				"diffie-hellman-group-exchange-sha256",
				"diffie-hellman-group-exchange-sha1",
				"diffie-hellman-group14-sha1",
				"diffie-hellman-group1-sha1",
			},
			Ciphers: []string{
				"aes128-cbc",
				"3des-cbc",
				"blowfish-cbc",
				"aes128-ctr",
				"aes192-ctr",
				"aes256-ctr",
			},
			MACs: []string{
				"hmac-sha1",
				"hmac-md5",
				"hmac-ripemd160",
			},
		}
	}

	port := t.SSHPort
	if port <= 0 {
		port = 22
	}
	addr := fmt.Sprintf("%s:%d", t.SSHHost, port)
	client, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		// Fallback automático: si estamos en modo estándar pero falla por incompatibilidad criptográfica con tomógrafo antiguo,
		// reintentar automáticamente con la capa legacy.
		if mode != "legacy" {
			legacyConfig := buildLegacyConfig(t.SSHUser, authMethods)
			if legClient, legErr := ssh.Dial("tcp", addr, legacyConfig); legErr == nil {
				c.SetMode("legacy")
				return legClient, nil
			}
		}
		return nil, fmt.Errorf("no se pudo conectar a %s: %w", addr, err)
	}

	return client, nil
}

// ExecuteCommand ejecuta un comando en el servidor remoto Linux y retorna la salida combinada.
func (c *SSHClient) ExecuteCommand(cmd string) (string, error) {
	client, err := c.connect()
	if err != nil {
		return "", err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("error al abrir sesión SSH: %w", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return string(output), fmt.Errorf("error ejecutando comando '%s': %s (%w)", cmd, string(output), err)
	}

	return string(output), nil
}

// TestConnection verifica si la conexión SSH al servidor Linux es exitosa.
func (c *SSHClient) TestConnection() (string, error) {
	out, err := c.ExecuteCommand("uname -a && uptime")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// sanitizeFilename previene vulnerabilidades de Path Traversal (evita salir de RemoteLogPath).
func (c *SSHClient) sanitizeFilename(filename string) (string, error) {
	t := c.GetTarget()
	cleanName := filepath.Clean(filename)
	if strings.Contains(cleanName, "..") || strings.HasPrefix(cleanName, "/") || strings.HasPrefix(cleanName, "\\") {
		return "", fmt.Errorf("nombre de archivo no válido o intento de path traversal: %s", filename)
	}
	return filepath.Join(t.RemoteLogPath, cleanName), nil
}

// sanitizeSubPath valida y limpia un subdirectorio opcional dentro de RemoteLogPath.
func (c *SSHClient) sanitizeSubPath(subPath string) (string, error) {
	t := c.GetTarget()
	if subPath == "" || subPath == "." {
		return t.RemoteLogPath, nil
	}
	clean := filepath.Clean(subPath)
	if strings.Contains(clean, "..") || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "\\") {
		return "", fmt.Errorf("subruta no válida o intento de path traversal: %s", subPath)
	}
	return filepath.Join(t.RemoteLogPath, clean), nil
}

// ListDirectory ejecuta un 'ls -lah' en la ruta configurada en RemoteLogPath (o en un subpath).
func (c *SSHClient) ListDirectory(subPath string) (*DirectoryListing, error) {
	targetPath, err := c.sanitizeSubPath(subPath)
	if err != nil {
		return nil, err
	}

	cmd := fmt.Sprintf(`ls -lah "%s"`, targetPath)
	raw, err := c.ExecuteCommand(cmd)
	if err != nil {
		return nil, err
	}

	entries := ParseLsOutput(raw, targetPath)

	return &DirectoryListing{
		RemotePath: targetPath,
		TotalItems: len(entries),
		RawOutput:  raw,
		Entries:    entries,
	}, nil
}

// ParseLsOutput procesa la salida en texto de 'ls -lah' y la convierte en una lista estructurada.
func ParseLsOutput(raw string, parentPath string) []DirectoryEntry {
	var entries []DirectoryEntry
	scanner := bufio.NewScanner(strings.NewReader(raw))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "total ") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 9 {
			perms := fields[0]
			owner := fields[2]
			group := fields[3]
			size := fields[4]
			modTime := fmt.Sprintf("%s %s %s", fields[5], fields[6], fields[7])
			name := strings.Join(fields[8:], " ")

			if name == "." || name == ".." {
				continue
			}

			isDir := strings.HasPrefix(perms, "d")
			entries = append(entries, DirectoryEntry{
				Name:        name,
				FullPath:    filepath.Join(parentPath, name),
				Permissions: perms,
				Owner:       owner,
				Group:       group,
				Size:        size,
				ModTime:     modTime,
				IsDir:       isDir,
			})
		}
	}

	return entries
}

// ListLogFiles lista los archivos de log ubicados en la ruta remota especificada.
func (c *SSHClient) ListLogFiles() ([]LogFileInfo, error) {
	t := c.GetTarget()
	cmd := fmt.Sprintf(`find "%s" -maxdepth 2 -type f \( -name "*.log" -o -name "*log*" -o -name "*.txt" \) -printf "%%f\t%%p\t%%s\t%%TY-%%Tm-%%Td %%TH:%%TM:%%TS\n" 2>/dev/null || ls -la "%s"`, t.RemoteLogPath, t.RemoteLogPath)

	out, err := c.ExecuteCommand(cmd)
	if err != nil && len(out) == 0 {
		return nil, fmt.Errorf("error al listar archivos en %s: %w", t.RemoteLogPath, err)
	}

	var files []LogFileInfo
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) >= 4 {
			files = append(files, LogFileInfo{
				Name:     parts[0],
				FullPath: parts[1],
				Size:     parts[2] + " bytes",
				ModTime:  parts[3],
			})
		} else {
			files = append(files, LogFileInfo{
				Name:     line,
				FullPath: filepath.Join(t.RemoteLogPath, line),
				Size:     "-",
				ModTime:  "-",
			})
		}
	}

	return files, nil
}

// ReadLogFile lee las últimas N líneas de un archivo remoto utilizando 'tail -n'.
func (c *SSHClient) ReadLogFile(filename string, lines int) (string, error) {
	targetPath, err := c.sanitizeFilename(filename)
	if err != nil {
		return "", err
	}

	if lines <= 0 {
		lines = 500
	}

	cmd := fmt.Sprintf(`tail -n %d "%s"`, lines, targetPath)
	return c.ExecuteCommand(cmd)
}

// executeCommandRaw ejecuta un comando remoto retornando stdout crudo en bytes (ideal para flujos binarios gzip).
func (c *SSHClient) executeCommandRaw(cmd string) ([]byte, error) {
	client, err := c.connect()
	if err != nil {
		return nil, err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("error al abrir sesión SSH: %w", err)
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	if err := session.Run(cmd); err != nil {
		return nil, fmt.Errorf("error ejecutando comando '%s': %s (%w)", cmd, strings.TrimSpace(stderr.String()), err)
	}
	return stdout.Bytes(), nil
}

// GetRemoteFileFingerprint obtiene una huella ligera (mtime:size) del archivo remoto para validar caché sin re-descargar (US-16).
func (c *SSHClient) GetRemoteFileFingerprint(filename string) (string, error) {
	targetPath, err := c.sanitizeFilename(filename)
	if err != nil {
		return "", err
	}
	cmd := fmt.Sprintf(`stat -c '%%Y:%%s' "%s" 2>/dev/null || ls -l "%s" 2>/dev/null`, targetPath, targetPath)
	out, err := c.ExecuteCommand(cmd)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// ReadFullLogFile lee el contenido íntegro de un archivo de log remoto sin truncar (US-01: SHA-256 y conteos exactos).
// Optimización US-16: intenta transferencia comprimida con gzip nivel 1 (reduce ~85-90% el tráfico SSH)
// y realiza fallback automático transparente a 'cat' si el servidor no dispone de gzip.
func (c *SSHClient) ReadFullLogFile(filename string) (string, error) {
	targetPath, err := c.sanitizeFilename(filename)
	if err != nil {
		return "", err
	}

	gzCmd := fmt.Sprintf(`gzip -1 -c "%s"`, targetPath)
	if gzBytes, gzErr := c.executeCommandRaw(gzCmd); gzErr == nil && len(gzBytes) > 2 && gzBytes[0] == 0x1f && gzBytes[1] == 0x8b {
		if gzReader, err := gzip.NewReader(bytes.NewReader(gzBytes)); err == nil {
			plainBytes, readErr := io.ReadAll(gzReader)
			_ = gzReader.Close()
			if readErr == nil {
				return string(plainBytes), nil
			}
		}
	}

	cmd := fmt.Sprintf(`cat "%s"`, targetPath)
	return c.ExecuteCommand(cmd)
}

// StreamLogFile ejecuta 'tail -f' en el archivo remoto y envía las líneas nuevas por el canal.
func (c *SSHClient) StreamLogFile(ctx context.Context, filename string, outputChan chan<- string) error {
	targetPath, err := c.sanitizeFilename(filename)
	if err != nil {
		return err
	}

	client, err := c.connect()
	if err != nil {
		return err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("error al abrir sesión SSH: %w", err)
	}
	defer session.Close()

	stdout, err := session.StdoutPipe()
	if err != nil {
		return fmt.Errorf("error conectando stdout pipe: %w", err)
	}

	cmd := fmt.Sprintf(`tail -n 100 -f "%s"`, targetPath)
	if err := session.Start(cmd); err != nil {
		return fmt.Errorf("error iniciando comando '%s': %w", cmd, err)
	}

	reader := bufio.NewReader(stdout)
	done := make(chan error, 1)

	go func() {
		for {
			select {
			case <-ctx.Done():
				done <- ctx.Err()
				return
			default:
				line, err := reader.ReadString('\n')
				if len(line) > 0 {
					outputChan <- line
				}
				if err != nil {
					if err != io.EOF {
						done <- err
					} else {
						done <- nil
					}
					return
				}
			}
		}
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGTERM)
		return ctx.Err()
	case err := <-done:
		return err
	}
}
