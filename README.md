# SMTP Gateway - Enterprise Email Relay

[![Go Version](https://img.shields.io/badge/Go-1.19+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen.svg)](README.md)

A high-performance SMTP gateway written in Go that provides email routing, authentication, and relay capabilities for enterprise applications.

## 🚀 Features

- **Multi-provider Routing** - Route emails based on domain patterns
- **Authentication Support** - PLAIN and LOGIN authentication mechanisms  
- **Queue Management** - Reliable email queuing with retry logic
- **Rate Limiting** - IP and user-based rate limiting
- **Web Dashboard** - Real-time monitoring and management
- **Enterprise Ready** - Production-grade reliability and security

## Quick Start

### 1. Build the Application

```bash
go build -o smtp-gateway ./cmd/smtp-gateway
```

### 2. Run with Default Configuration

```bash
./smtp-gateway
```

This starts the server on `localhost:2525` with authentication disabled.

### 3. Run with Custom Configuration

```bash
./smtp-gateway -config config.json
```

## Configuration

The SMTP gateway uses JSON configuration files. See `config.json` for a basic example and `config-production.json` for a production-ready setup.

### Configuration Options

#### Server Settings
- `host`: Bind address (default: "0.0.0.0")
- `port`: Listen port (default: 2525)
- `domain`: Server domain name
- `max_message_bytes`: Maximum message size in bytes
- `max_recipients`: Maximum recipients per message
- `read_timeout`: Read timeout duration
- `write_timeout`: Write timeout duration
- `allow_insecure_auth`: Allow auth over non-TLS connections

#### Authentication
- `enabled`: Enable/disable authentication
- `mechanism`: SASL mechanism (PLAIN, LOGIN, CRAM-MD5, ALL)
- `users`: Username/password pairs

#### TLS/SSL
- `enabled`: Enable TLS support
- `cert_file`: Path to certificate file
- `key_file`: Path to private key file
- `min_tls_version`: Minimum TLS version (1.0, 1.1, 1.2, 1.3)

#### Logging
- `level`: Log level (DEBUG, INFO, WARN, ERROR)
- `format`: Output format (json, text)
- `output`: Output destination (stdout, stderr, or file path)

#### Routing
- `default_relay`: Default relay server
- `routes`: Domain-specific routing rules

## Testing

Run the comprehensive test suite:

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Run specific module tests
go test ./internal/auth -v
go test ./internal/config -v
go test ./internal/logging -v
go test ./internal/server -v
```

## Project Structure

```
smtp-gateway/
├── cmd/smtp-gateway/           # Main application entry point
│   ├── main.go
│   └── main_test.go
├── internal/
│   ├── auth/                   # Authentication module
│   │   ├── auth.go
│   │   └── auth_test.go
│   ├── config/                 # Configuration management
│   │   ├── config.go
│   │   └── config_test.go
│   ├── logging/                # Structured logging
│   │   ├── logger.go
│   │   └── logger_test.go
│   └── server/                 # SMTP server implementation
│       ├── server.go
│       └── server_test.go
├── config.json                 # Development configuration
├── config-production.json      # Production configuration
├── go.mod
├── go.sum
└── README.md
```

## Security Features

### Authentication
- Multiple SASL mechanisms supported
- Configurable user database
- Failed authentication logging
- Brute force protection via logging

### TLS/SSL
- Configurable TLS certificates
- Minimum TLS version enforcement
- Secure connection logging

### Logging & Monitoring
- Structured JSON logging
- Security event tracking
- Connection monitoring
- Email processing audit trail

### Input Validation
- Configuration validation
- Message size limits
- Recipient count limits
- Timeout protections

## Production Deployment

### 1. System Service

Create a systemd service file:

```ini
[Unit]
Description=SMTP Gateway
After=network.target

[Service]
Type=simple
User=smtp-gateway
Group=smtp-gateway
ExecStart=/usr/local/bin/smtp-gateway -config /etc/smtp-gateway/config.json
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 2. Log Rotation

Configure log rotation in `/etc/logrotate.d/smtp-gateway`:

```
/var/log/smtp-gateway/*.log {
    daily
    rotate 30
    compress
    delaycompress
    missingok
    notifempty
    create 644 smtp-gateway smtp-gateway
    postrotate
        systemctl reload smtp-gateway
    endscript
}
```

### 3. Firewall Configuration

Open the SMTP port:

```bash
# For port 25 (standard SMTP)
sudo ufw allow 25/tcp

# For custom port (e.g., 2525)
sudo ufw allow 2525/tcp
```

### 4. TLS Certificate Setup

Generate self-signed certificates for testing:

```bash
# Generate private key
openssl genrsa -out smtp-gateway.key 2048

# Generate certificate
openssl req -new -x509 -key smtp-gateway.key -out smtp-gateway.crt -days 365
```

For production, use certificates from a trusted CA or Let's Encrypt.

## Development

### Adding New Features

1. Create the feature module in `internal/`
2. Implement comprehensive tests (aim for 95%+ coverage)
3. Update configuration structures if needed
4. Add integration points in the server module
5. Update documentation

### Code Quality

- Follow Go best practices
- Maintain test coverage above 90%
- Use structured logging for all events
- Validate all inputs
- Handle errors gracefully

## API and Integration

The SMTP gateway implements the standard SMTP protocol (RFC 5321) and extensions:

- **AUTH** (RFC 2554) - Authentication
- **STARTTLS** (RFC 3207) - TLS upgrade
- **8BITMIME** (RFC 1652) - 8-bit MIME
- **ENHANCEDSTATUSCODES** (RFC 2034) - Enhanced status codes

### Example SMTP Session

```
C: EHLO client.example.com
S: 250-smtp-gateway.local
S: 250-AUTH PLAIN LOGIN CRAM-MD5
S: 250-STARTTLS
S: 250 8BITMIME

C: AUTH PLAIN dGVzdAB0ZXN0AHBhc3M=
S: 235 Authentication successful

C: MAIL FROM:<sender@example.com>
S: 250 OK

C: RCPT TO:<recipient@example.com>
S: 250 OK

C: DATA
S: 354 Start mail input; end with <CRLF>.<CRLF>
C: Subject: Test Message
C: 
C: This is a test message.
C: .
S: 250 Message accepted
```

## Troubleshooting

### Common Issues

1. **Port binding errors**: Ensure the port is not in use and you have permissions
2. **TLS certificate errors**: Verify certificate and key file paths and permissions
3. **Authentication failures**: Check username/password configuration
4. **Configuration errors**: Validate JSON syntax and required fields

### Debug Mode

Enable debug logging for detailed troubleshooting:

```json
{
  "logging": {
    "level": "DEBUG",
    "format": "json",
    "output": "stdout"
  }
}
```

### Log Analysis

Key log events to monitor:

- `event_type: "auth"` - Authentication attempts
- `event_type: "security"` - Security events
- `event_type: "email"` - Email processing
- `event_type: "connection"` - Connection events
- `event_type: "smtp"` - SMTP protocol events

## License

This project is licensed under the MIT License. See LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Ensure all tests pass
5. Submit a pull request

## Support

For support and questions:

- Create an issue on GitHub
- Check the troubleshooting section
- Review the comprehensive test suite for usage examples
