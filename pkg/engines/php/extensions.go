package php

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ExtMeta struct {
	Name     string
	Category string
	Desc     string
	IsZend   bool
}

var ExtensionMetadata = map[string]ExtMeta{
	"curl":       {Name: "cURL", Category: "Network", Desc: "HTTP/HTTPS requests, REST API client, file transfers"},
	"openssl":    {Name: "OpenSSL", Category: "Security", Desc: "Cryptographic functions, TLS/SSL streams, HTTPS"},
	"mbstring":   {Name: "MBString", Category: "String", Desc: "Multibyte string support (UTF-8, Unicode)"},
	"fileinfo":   {Name: "FileInfo", Category: "File System", Desc: "Detects file MIME types securely"},
	"gd":         {Name: "GD Library", Category: "Media", Desc: "Image creation, resizing, cropping (JPEG, PNG, WebP)"},
	"intl":       {Name: "Intl (ICU)", Category: "Localization", Desc: "Internationalization, number/date formatting, collations"},
	"zip":        {Name: "Zip", Category: "Compression", Desc: "Read and write ZIP archives"},
	"bz2":        {Name: "Bzip2", Category: "Compression", Desc: "Bzip2 compression support"},
	"pdo_mysql":  {Name: "PDO MySQL", Category: "Database", Desc: "Database driver for MySQL / MariaDB via PDO"},
	"mysqli":     {Name: "MySQLi", Category: "Database", Desc: "Improved MySQL driver (procedural & OOP)"},
	"pdo_sqlite": {Name: "PDO SQLite", Category: "Database", Desc: "SQLite 3 database driver via PDO"},
	"sqlite3":    {Name: "SQLite 3", Category: "Database", Desc: "SQLite database engine"},
	"pdo_pgsql":  {Name: "PDO PostgreSQL", Category: "Database", Desc: "PostgreSQL database driver via PDO"},
	"pgsql":      {Name: "PostgreSQL", Category: "Database", Desc: "Native PostgreSQL client driver"},
	"sodium":     {Name: "Sodium", Category: "Security", Desc: "Modern cryptography (Argon2, ChaCha20, Poly1305)"},
	"exif":       {Name: "EXIF", Category: "Media", Desc: "Read EXIF metadata from photos/camera images"},
	"ftp":        {Name: "FTP", Category: "Network", Desc: "File Transfer Protocol client functions"},
	"soap":       {Name: "SOAP", Category: "Network", Desc: "SOAP XML web services client and server"},
	"sockets":    {Name: "Sockets", Category: "Network", Desc: "Low-level socket communication"},
	"xmlrpc":     {Name: "XML-RPC", Category: "Network", Desc: "XML-RPC protocol functions"},
	"xsl":        {Name: "XSL", Category: "XML", Desc: "XSL transformations using libxslt"},
	"tidy":       {Name: "Tidy", Category: "Markup", Desc: "Clean and repair HTML/XML documents"},
	"ffi":        {Name: "FFI", Category: "Advanced", Desc: "Foreign Function Interface (call C functions from PHP)"},
	"opcache":    {Name: "Zend OPcache", Category: "Performance", Desc: "Precompiled script bytecode caching in shared memory", IsZend: true},
	"xdebug":     {Name: "Xdebug", Category: "Debugging", Desc: "Step debugger and profiler for PHP", IsZend: true},
}

type ExtensionInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DLL         string `json:"dll"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IsZend      bool   `json:"isZend"`
	Enabled     bool   `json:"enabled"`
}

var CanonicalDirectiveDefaults = map[string]string{
	"memory_limit":        "128M",
	"upload_max_filesize": "2M",
	"post_max_size":       "8M",
	"max_execution_time":  "30",
	"display_errors":      "Off",
	"date.timezone":       "UTC",
	"opcache.enable":      "1",
}

var canonicalDirectiveKeys = []string{
	"memory_limit",
	"upload_max_filesize",
	"post_max_size",
	"max_execution_time",
	"display_errors",
	"date.timezone",
	"opcache.enable",
}

func cleanExtID(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	lower = strings.TrimPrefix(lower, "php_")
	lower = strings.TrimSuffix(lower, ".dll")
	return lower
}

func (e *Engine) ResolveVersionDir(versionID string) (string, error) {
	trimmed := strings.TrimSpace(versionID)
	if trimmed == "" || strings.EqualFold(trimmed, "current") {
		cur := e.GetCurrent()
		if cur == nil {
			return "", fmt.Errorf("no active PHP version selected")
		}
		return cur.Path, nil
	}

	direct := filepath.Join(e.paths.EngineVersionsDir("php"), trimmed)
	if fi, err := os.Stat(direct); err == nil && fi.IsDir() {
		return direct, nil
	}

	installed := e.ListInstalled()
	for _, v := range installed {
		if strings.EqualFold(v.ID, trimmed) || strings.EqualFold(v.Version, trimmed) {
			return v.Path, nil
		}
	}

	return "", fmt.Errorf("PHP version '%s' not found", versionID)
}

func (e *Engine) GetExtensions(versionID string) ([]ExtensionInfo, error) {
	vDir, err := e.ResolveVersionDir(versionID)
	if err != nil {
		return nil, err
	}

	phpIniPath := filepath.Join(vDir, "php.ini")
	iniBytes, err := os.ReadFile(phpIniPath)
	if err != nil {
		return nil, fmt.Errorf("php.ini not found in %s", vDir)
	}
	iniContent := string(iniBytes)

	extDir := filepath.Join(vDir, "ext")
	availableDlls := make(map[string]string)

	if entries, err := os.ReadDir(extDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasSuffix(strings.ToLower(name), ".dll") {
				id := cleanExtID(name)
				availableDlls[id] = name
			}
		}
	}

	// OPcache fallback check
	if _, ok := availableDlls["opcache"]; !ok {
		if _, err := os.Stat(filepath.Join(extDir, "php_opcache.dll")); err == nil {
			availableDlls["opcache"] = "php_opcache.dll"
		} else if _, err := os.Stat(filepath.Join(vDir, "php_opcache.dll")); err == nil {
			availableDlls["opcache"] = "php_opcache.dll"
		}
	}

	list := make([]ExtensionInfo, 0, len(availableDlls))
	for id, dll := range availableDlls {
		meta, ok := ExtensionMetadata[id]
		if !ok {
			meta = ExtMeta{
				Name:     strings.ToUpper(id),
				Category: "General",
				Desc:     fmt.Sprintf("PHP extension (%s)", dll),
			}
		}

		isZend := meta.IsZend || id == "opcache" || id == "xdebug"
		var re *regexp.Regexp
		if isZend {
			re = regexp.MustCompile(fmt.Sprintf(`(?mi)^\s*zend_extension\s*=\s*["']?(?:php_)?%s(?:\.dll)?["']?(?:[ \t]*;[^\r\n]*)?[ \t]*\r?$`, regexp.QuoteMeta(id)))
		} else {
			re = regexp.MustCompile(fmt.Sprintf(`(?mi)^\s*extension\s*=\s*["']?(?:php_)?%s(?:\.dll)?["']?(?:[ \t]*;[^\r\n]*)?[ \t]*\r?$`, regexp.QuoteMeta(id)))
		}
		enabled := re.MatchString(iniContent)

		list = append(list, ExtensionInfo{
			ID:          id,
			Name:        meta.Name,
			DLL:         dll,
			Category:    meta.Category,
			Description: meta.Desc,
			IsZend:      isZend,
			Enabled:     enabled,
		})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Category != list[j].Category {
			return list[i].Category < list[j].Category
		}
		return list[i].Name < list[j].Name
	})

	return list, nil
}

func setExtensionInFile(phpIniPath, extID string, enable bool) error {
	b, err := os.ReadFile(phpIniPath)
	if err != nil {
		return fmt.Errorf("php.ini not found in %s", filepath.Dir(phpIniPath))
	}
	content := string(b)

	cleanID := cleanExtID(extID)
	if cleanID == "" {
		return fmt.Errorf("extension id cannot be empty")
	}

	meta := ExtensionMetadata[cleanID]
	directiveKey := "extension"
	if meta.IsZend || cleanID == "opcache" || cleanID == "xdebug" {
		directiveKey = "zend_extension"
	}

	activePattern := regexp.MustCompile(fmt.Sprintf(`(?mi)^([ \t]*%s[ \t]*=[ \t]*["']?(?:php_)?%s(?:\.dll)?["']?(?:[ \t]*;[^\r\n]*)?)[ \t]*(\r?)$`, regexp.QuoteMeta(directiveKey), regexp.QuoteMeta(cleanID)))
	commentedPattern := regexp.MustCompile(fmt.Sprintf(`(?mi)^([ \t]*;[ \t]*%s[ \t]*=[ \t]*["']?(?:php_)?%s(?:\.dll)?["']?(?:[ \t]*;[^\r\n]*)?)[ \t]*(\r?)$`, regexp.QuoteMeta(directiveKey), regexp.QuoteMeta(cleanID)))
	leadingSemi := regexp.MustCompile(`^[ \t]*;[ \t]*`)

	if enable {
		if activePattern.MatchString(content) {
			return nil
		}
		if commentedPattern.MatchString(content) {
			content = commentedPattern.ReplaceAllStringFunc(content, func(m string) string {
				return leadingSemi.ReplaceAllString(m, "")
			})
		} else {
			marker := "; Module Settings ;"
			if strings.Contains(content, marker) {
				content = strings.Replace(content, marker, fmt.Sprintf("%s=%s\r\n\r\n%s", directiveKey, cleanID, marker), 1)
			} else {
				if len(content) > 0 && !strings.HasSuffix(content, "\n") {
					content += "\r\n"
				}
				content += fmt.Sprintf("%s=%s\r\n", directiveKey, cleanID)
			}
		}
	} else {
		if activePattern.MatchString(content) {
			content = activePattern.ReplaceAllStringFunc(content, func(m string) string {
				return ";" + m
			})
		}
	}

	return os.WriteFile(phpIniPath, []byte(content), 0644)
}

func (e *Engine) SetExtensionStatus(versionID, extID string, enable bool) error {
	vDir, err := e.ResolveVersionDir(versionID)
	if err != nil {
		return err
	}
	return setExtensionInFile(filepath.Join(vDir, "php.ini"), extID, enable)
}

func readDirectivesFromFile(phpIniPath string) (map[string]string, error) {
	b, err := os.ReadFile(phpIniPath)
	if err != nil {
		return nil, fmt.Errorf("php.ini not found")
	}
	content := string(b)

	result := make(map[string]string, len(CanonicalDirectiveDefaults))
	for k, def := range CanonicalDirectiveDefaults {
		result[k] = def
	}

	for _, k := range canonicalDirectiveKeys {
		re := regexp.MustCompile(fmt.Sprintf(`(?mi)^\s*%s\s*=\s*([^\r\n;]*)`, regexp.QuoteMeta(k)))
		all := re.FindAllStringSubmatch(content, -1)
		if len(all) > 0 {
			// Last active directive wins (matching PHP INI semantics)
			val := strings.TrimSpace(all[len(all)-1][1])
			val = strings.Trim(val, `"'`)
			result[k] = val
		}
	}

	return result, nil
}

func updateDirectivesInFile(phpIniPath string, updates map[string]string) (map[string]string, error) {
	b, err := os.ReadFile(phpIniPath)
	if err != nil {
		return nil, fmt.Errorf("php.ini not found")
	}
	content := string(b)

	// Sort keys deterministically
	keys := make([]string, 0, len(updates))
	for k := range updates {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := updates[k]
		replacementLine := fmt.Sprintf("%s = %s", k, v)
		reActive := regexp.MustCompile(fmt.Sprintf(`(?mi)^([ \t]*%s[ \t]*=)[^\r\n]*`, regexp.QuoteMeta(k)))
		reCommented := regexp.MustCompile(fmt.Sprintf(`(?mi)^([ \t]*;[ \t]*%s[ \t]*=)[^\r\n]*`, regexp.QuoteMeta(k)))

		if reActive.MatchString(content) {
			content = reActive.ReplaceAllStringFunc(content, func(string) string {
				return replacementLine
			})
		} else if reCommented.MatchString(content) {
			content = reCommented.ReplaceAllStringFunc(content, func(string) string {
				return replacementLine
			})
		} else {
			if len(content) > 0 && !strings.HasSuffix(content, "\n") {
				content += "\r\n"
			}
			content += replacementLine + "\r\n"
		}
	}

	if err := os.WriteFile(phpIniPath, []byte(content), 0644); err != nil {
		return nil, err
	}
	return readDirectivesFromFile(phpIniPath)
}

func (e *Engine) GetDirectives(versionID string) (map[string]string, error) {
	vDir, err := e.ResolveVersionDir(versionID)
	if err != nil {
		return nil, err
	}
	return readDirectivesFromFile(filepath.Join(vDir, "php.ini"))
}

func (e *Engine) UpdateDirectives(versionID string, updates map[string]string) (map[string]string, error) {
	vDir, err := e.ResolveVersionDir(versionID)
	if err != nil {
		return nil, err
	}
	return updateDirectivesInFile(filepath.Join(vDir, "php.ini"), updates)
}
