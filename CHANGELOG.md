# Changelog

All notable changes to ConfigMate will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned Features
- TOML file format support
- Remote configuration sources (HTTP, S3)
- Configuration encryption/decryption
- Configuration schema validation
- Web UI for configuration management

## [1.0.0] - 2025-10-19

### Added
- Initial release of ConfigMate
- Multi-source configuration loading (.env, JSON, YAML)
- Struct-based type-safe configuration
- Environment variable override support
- Required field validation
- Default values via struct tags
- Hot reload with file watching
- Configuration caching with TTL
- Structured logging interface
- Metrics collection
- Context support for timeouts/cancellation
- Security features (path traversal protection, file size limits)
- Comprehensive test suite (>85% coverage)
- Example application
- Documentation (README, CONTRIBUTING, CODE_OF_CONDUCT)

### Features in Detail

#### Core Functionality
- **Multi-format Support**: Load from .env, JSON, and YAML files
- **Type Safety**: Compile-time type checking with struct tags
- **Validation**: Required fields and default values
- **Precedence**: Configurable source precedence (defaults → files → env)

#### Advanced Features
- **Hot Reload**: Watch files for changes and auto-reload
- **Caching**: Optional configuration caching with configurable TTL
- **Security**: Built-in path validation and file size limits
- **Context Support**: Timeout and cancellation support
- **Logging**: Structured logging with configurable levels
- **Metrics**: Track load count, errors, cache hits, etc.

#### Developer Experience
- **Clean API**: Simple `Load()` function for basic use
- **Flexible Options**: Functional options pattern for advanced config
- **Great Documentation**: Comprehensive README with examples
- **Well Tested**: >85% test coverage with benchmarks

### Configuration Options
- `WithPrefix(string)` - Set environment variable prefix
- `WithWatch(bool)` - Enable file watching
- `WithCache(bool)` - Enable configuration caching
- `WithCacheTTL(duration)` - Set cache expiration
- `WithLogger(Logger)` - Custom logger
- `WithMetrics(Metrics)` - Custom metrics collector
- `WithSecureMode(bool)` - Enable security checks
- `WithOnReload(func)` - Reload callback
- `WithEnvOverride(bool)` - ENV override behavior
- `WithFailOnMissingFile(bool)` - File existence checking
- `WithValidator(func)` - Custom validation

### Security
- Path traversal attack prevention
- Maximum file size enforcement (10MB default)
- Extension whitelist (.env, .json, .yaml, .yml only)
- Path depth limits
- Secure default configuration

### Documentation
- Comprehensive README with examples
- API documentation with godoc
- Contributing guidelines
- Code of conduct
- Example application
- Troubleshooting guide

### Testing
- Unit tests for all packages
- Integration tests
- Benchmark tests
- Table-driven tests
- >85% code coverage

## [0.2.0] - 2025-10-15 (Pre-release)

### Added
- Hot reload functionality
- Configuration caching
- Metrics collection
- Logging interface

### Changed
- Refactored internal structure
- Improved error messages
- Enhanced documentation

### Fixed
- Nested struct population bug
- Environment variable mapping for nested structs
- YAML parser handling of maps

## [0.1.0] - 2025-10-10 (Pre-release)

### Added
- Initial development release
- Basic configuration loading
- .env file support
- JSON and YAML support
- Struct tag parsing
- Validation framework

---

## Release Categories

### Added
- New features

### Changed
- Changes to existing functionality

### Deprecated
- Features marked for removal

### Removed
- Removed features

### Fixed
- Bug fixes

### Security
- Security fixes and improvements

---

## Version History

- **1.0.0** - First stable release (2025-10-19)
- **0.2.0** - Pre-release with advanced features (2025-10-15)
- **0.1.0** - Initial development release (2025-10-10)

---

[Unreleased]: https://github.com/psmohan/configmate/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/psmohan/configmate/releases/tag/v1.0.0
[0.2.0]: https://github.com/psmohan/configmate/releases/tag/v0.2.0
[0.1.0]: https://github.com/psmohan/configmate/releases/tag/v0.1.0
