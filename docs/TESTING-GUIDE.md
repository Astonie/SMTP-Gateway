# 🧪 SMTP Gateway Real-World Testing Guide

This guide provides comprehensive testing scenarios for your SMTP gateway using real email providers and realistic conditions.

## 📋 Prerequisites

### 1. Email Provider Setup
Before testing, you need credentials for real email providers:

#### Gmail Setup (Recommended for testing)
1. Create a Gmail account or use existing
2. Enable 2-Factor Authentication
3. Generate an App Password:
   - Go to Google Account Settings
   - Security → App passwords
   - Generate password for "Mail"
   - Use this password (not your regular password)

#### SendGrid Setup (For production testing)
1. Sign up at https://sendgrid.com/
2. Verify your account
3. Create an API key
4. Use `apikey` as username and API key as password

#### Outlook/Hotmail Setup
1. Create Outlook account
2. Use regular credentials (may need app password)

### 2. Configure Real Routing
Edit `config-realworld-test.json` and replace placeholders:

```json
"routing": {
  "default_relay": "smtp://your-gmail@gmail.com:your-app-password@smtp.gmail.com:587",
  "routes": {
    "gmail.com": "smtp://your-gmail@gmail.com:your-app-password@smtp.gmail.com:587"
  }
}
```

## 🚀 Testing Scenarios

### 1. Basic Functionality Test
```bash
# Start the SMTP gateway
.\smtp-gateway.exe -config config-realworld-test.json -gui-port 8085

# Test with your real email
python test-smtp.py --to your-email@gmail.com --test simple
```

### 2. HTML Email Test
```bash
python test-smtp.py --to your-email@gmail.com --test html
```

### 3. Attachment Test
```bash
python test-smtp.py --to your-email@gmail.com --test attachment
```

### 4. Performance Test
```bash
# Send 20 emails to test performance
python test-smtp.py --to your-email@gmail.com --test performance --count 20
```

### 5. Rate Limiting Test
```bash
python test-smtp.py --to your-email@gmail.com --test rate-limit
```

### 6. Authentication Test
```bash
python test-smtp.py --to your-email@gmail.com --test auth
```

### 7. Comprehensive Test Suite
```bash
python test-smtp.py --to your-email@gmail.com --test all
```

## 📊 Monitoring During Tests

1. **Web Interface**: Monitor at http://localhost:8085/monitoring
2. **Logs**: Watch real-time logs in the terminal
3. **Queue**: Check queue status at http://localhost:8085/queue
4. **Rate Limits**: Monitor at http://localhost:8085/rate-limit

## 🔧 Advanced Testing Scenarios

### Multi-User Testing
Test with different authenticated users:

```bash
# Test as admin user
python test-smtp.py --username admin --password admin123 --to test@gmail.com

# Test as regular user
python test-smtp.py --username testuser --password testpass123 --to test@gmail.com
```

### Domain-Specific Routing Test
Send emails to different domains to test routing:

```bash
# This will use gmail.com route
python test-smtp.py --to recipient@gmail.com

# This will use default route
python test-smtp.py --to recipient@yahoo.com
```

### Load Testing
For heavy load testing:

```bash
# Send 100 emails rapidly
python test-smtp.py --to your-email@gmail.com --test performance --count 100
```

## 🐛 Troubleshooting

### Common Issues and Solutions

1. **Authentication Failed**
   - Check email provider credentials
   - Ensure app passwords are used for Gmail
   - Verify 2FA is enabled where required

2. **Connection Refused**
   - Check SMTP gateway is running
   - Verify port 2526 is accessible
   - Check firewall settings

3. **Rate Limiting Triggered**
   - Check rate limit configuration
   - Monitor rate limit stats in GUI
   - Adjust limits if needed for testing

4. **Queue Issues**
   - Check queue directory permissions
   - Monitor queue status in web interface
   - Check disk space

### Debug Mode
For detailed debugging, modify the config:

```json
"logging": {
  "level": "DEBUG",
  "format": "json",
  "output": "stdout"
}
```

## 📈 Expected Results

### Successful Test Indicators
- ✅ Emails appear in recipient inbox
- ✅ No authentication errors
- ✅ Queue processes messages correctly
- ✅ Rate limiting works as expected
- ✅ Web interface shows accurate statistics

### Performance Benchmarks
- **Single email**: < 1 second
- **10 emails**: < 10 seconds
- **100 emails**: < 2 minutes (depending on provider limits)

## 🔒 Security Testing

### Test Authentication Security
```bash
# Test with wrong credentials (should fail)
python test-smtp.py --username wrong --password wrong --to test@gmail.com
```

### Test Rate Limiting
```bash
# Rapid sending to trigger limits
python test-smtp.py --to test@gmail.com --test rate-limit
```

## 📧 Real-World Email Providers Configuration

### Gmail
```json
"gmail.com": "smtp://username%40gmail.com:app-password@smtp.gmail.com:587"
```

### SendGrid
```json
"sendgrid.net": "smtp://apikey:SG.your-api-key@smtp.sendgrid.net:587"
```

### Outlook
```json
"outlook.com": "smtp://username%40outlook.com:password@smtp-mail.outlook.com:587"
```

### Amazon SES
```json
"amazonses.com": "smtp://AKIAIOSFODNN7EXAMPLE:wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY@email-smtp.us-east-1.amazonaws.com:587"
```

## 🎯 Testing Checklist

- [ ] Basic SMTP connection works
- [ ] Authentication succeeds with valid credentials
- [ ] Authentication fails with invalid credentials
- [ ] Simple text emails are delivered
- [ ] HTML emails are delivered correctly
- [ ] Email attachments work
- [ ] Queue processes messages
- [ ] Rate limiting activates appropriately
- [ ] Web interface shows accurate statistics
- [ ] Different domain routing works
- [ ] Performance meets requirements
- [ ] Error handling works correctly

## 🚨 Production Readiness Tests

Before going to production, ensure:

1. **Security Tests Pass**
   - Authentication required
   - Rate limiting active
   - TLS configured (for production)

2. **Performance Tests Pass**
   - Handles expected load
   - Queue processes efficiently
   - Memory usage stable

3. **Reliability Tests Pass**
   - Handles network failures gracefully
   - Retries work correctly
   - Logging provides adequate detail

4. **Monitoring Works**
   - Web interface accessible
   - Statistics accurate
   - Alerts configured (if needed)

## 📞 Support and Next Steps

After successful testing:
1. Configure TLS certificates for production
2. Set up proper DNS records
3. Configure monitoring and alerting
4. Set production-appropriate rate limits
5. Implement backup and recovery procedures
