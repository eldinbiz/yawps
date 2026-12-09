# PHP INI and Extension Management Specification

## Purpose

Resolve target PHP installations, inspect `ext/*.dll` extensions enriched with curated category and Zend metadata, enable or disable `extension=` and `zend_extension=` entries in `php.ini`, and read or update core `php.ini` runtime directives.

## Requirements

### Requirement: Target Version Directory Resolution

Configuration operations SHALL resolve a target PHP version directory from `"current"` or empty string (`<baseDir>/engines/php/current`), a direct folder name under `<baseDir>/engines/php/versions/`, or a case-insensitive installed ID or version string.

#### Scenario: Resolve Active Current Version

- **WHEN** `PhpGetExtensions("")` or `ResolveVersionDir("current")` is called while an active PHP version is selected
- **THEN** `ResolveVersionDir` resolves the path referenced by `<baseDir>/engines/php/current`

#### Scenario: Resolve Fails When Unmatched or No Active Version

- **WHEN** `versionId` is `"current"` with no active junction or matches no installed folder
- **THEN** the operation fails with an error without touching any `php.ini`

#### Scenario: Runtime Parity — Case Sensitivity and Error Messages

- **WHEN** `ResolveVersionDir` executes in the Go single runtime (`pkg/engines/php`)
- **THEN** Go checks `<baseDir>/engines/php/versions/<versionId>` via `os.Stat` (`IsDir()`), then matches `ListInstalled` case-insensitively on `ID` or `Version`, returning `"no active PHP version selected"` or `"PHP version '<id>' not found"`

### Requirement: Extension DLL Discovery and Metadata Enrichment

Extension listing SHALL scan `<versionDir>/ext/*.dll` (plus `php_opcache.dll` fallback in `ext/` or `<versionDir>`), strip `php_` case-sensitively/insensitively and `.dll`, enrich IDs from the 25-entry metadata catalog (defaulting unknown DLLs to `"General"`), detect `php.ini` state, and sort by `category` then `name`.

#### Scenario: Discover Standard and Zend Extensions

- **WHEN** `<versionDir>/ext/` contains `php_curl.dll` and `php_opcache.dll`, and `php.ini` has `extension=curl` active and `;zend_extension=opcache` commented
- **THEN** `PhpGetExtensions` returns `curl` with `category: "Network", isZend: false, enabled: true` and `opcache` with `category: "Performance", isZend: true, enabled: false`

#### Scenario: Uncatalogued Extension DLL Uses General Fallback

- **WHEN** `<versionDir>/ext/` contains an uncatalogued DLL such as `php_redis.dll`
- **THEN** the extension appears with `id: "redis"`, `name: "REDIS"`, `category: "General"`, `description: "PHP extension (php_redis.dll)"`, and `isZend: false`

#### Scenario: Runtime Parity — Missing php.ini and Prefix Stripping

- **WHEN** `<versionDir>/php.ini` is missing or DLL names use mixed casing (`PHP_CURL.DLL`)
- **THEN** Go strips `php_` case-insensitively, rejects missing `php.ini` with `"php.ini not found in <versionDir>"` propagated through `App.PhpGetExtensions`, and marks `opcache`/`xdebug` with `isZend: true`

### Requirement: In-Place php.ini Extension Toggling

Enabling or disabling an extension SHALL mutate `<versionDir>/php.ini` in place using `zend_extension=` for `isZend` extensions (`opcache`, `xdebug`) and `extension=` for standard extensions without corrupting `$` characters, and return the refreshed `ExtensionInfo[]` list.

#### Scenario: Enable Commented Extension Uncomments Existing Line

- **WHEN** `SetExtensionStatus` enables an extension whose `;extension=<id>` (or `;zend_extension=<id>`) line exists in `php.ini`
- **THEN** the leading `;` and whitespace are removed in place and `php.ini` is saved

#### Scenario: Enable Missing Extension Inserts Before Module Settings Marker

- **WHEN** `SetExtensionStatus` enables an extension with no matching active or commented line in `php.ini`
- **THEN** `<directiveKey>=<cleanId>` is inserted immediately before `; Module Settings ;` if present, or appended at EOF otherwise

#### Scenario: Disable Active Extension Comments Out Line

- **WHEN** `SetExtensionStatus` disables an active extension
- **THEN** matching active lines are prefixed with `;` in `php.ini` via literal replacement
- **AND** `PhpSetExtensionStatus` returns the refreshed `ExtensionInfo[]` list (or an error if `php.ini` does not exist)

### Requirement: Core php.ini Directive Retrieval and Updates

`GetDirectives` and `UpdateDirectives` SHALL read and update the 7 canonical dotted PHP directives (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `display_errors`, `date.timezone`, `opcache.enable`) in `<versionDir>/php.ini` using literal-safe replacement and return the refreshed map.

#### Scenario: Read Directives From Existing php.ini

- **WHEN** `PhpGetDirectives` reads a `php.ini` with `memory_limit = 512M` and `date.timezone = "Asia/Tokyo"`
- **THEN** Go returns `{ "memory_limit": "512M", "date.timezone": "Asia/Tokyo", ... }` across the 7 canonical dotted keys (defaulting only when keys are absent or commented)

#### Scenario: Update Active Commented or Missing Directives

- **WHEN** `PhpUpdateDirectives` applies a map of canonical dotted directive keys and values (including `$1` tokens) to `php.ini`
- **THEN** matching active or `;`-commented lines are replaced literally via `ReplaceAllStringFunc`, missing keys are appended at EOF, and the refreshed `map[string]string` is returned

#### Scenario: Missing php.ini Fails Directive Operations

- **WHEN** `<versionDir>/php.ini` does not exist
- **THEN** `GetDirectives`, `UpdateDirectives`, `App.PhpGetDirectives`, and `App.PhpUpdateDirectives` return and propagate a `"php.ini not found"` error

#### Scenario: Runtime Parity — Directives Key Mismatch, Key Count and Regex Behavior

- **WHEN** `app.js` loads or saves `PHP Settings` against Go/Wails after Node retirement
- **THEN** both Go and `app.js` standardize on the 7 canonical dotted directive keys (`date.timezone`, `opcache.enable`, etc.), eliminating prior snake_case/dotted drift, returning the refreshed `map[string]string` from `PhpUpdateDirectives`, and escaping dots and `$` tokens cleanly
