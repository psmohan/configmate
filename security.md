# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability in ConfigMate, please report it by emailing opsecurity@gmail.com.

Please include:

- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

We will respond within 48 hours and work with you to understand and resolve the issue.

## Security Features

ConfigMate includes several built-in security features:

1. **Path Traversal Protection**: Validates file paths to prevent directory traversal attacks
2. **File Size Limits**: Prevents loading of excessively large files (10MB default)
3. **Extension Validation**: Only allows whitelisted file extensions
4. **Secure Mode**: Optional strict security validation

## Best Practices

1. Always validate configuration values in production
2. Use environment variables for sensitive data
3. Enable secure mode for production deployments
4. Regularly update to the latest version
5. Never commit sensitive configuration files to version control
