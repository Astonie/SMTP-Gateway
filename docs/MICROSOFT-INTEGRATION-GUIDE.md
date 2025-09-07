# Microsoft Graph to SMTP Gateway Migration Guide

## Overview
This guide helps you migrate from Microsoft Graph API email sending to using our SMTP Gateway for the `apps@mitra.mw` email account.

## Benefits of Using SMTP Gateway
- **Simplified Configuration**: No need for OAuth tokens, client secrets, or token refresh logic
- **Better Reliability**: SMTP is more stable than REST API calls
- **Enhanced Monitoring**: Full logging and monitoring through our gateway dashboard
- **Rate Limiting**: Built-in protection against sending limits
- **Queue Management**: Automatic retry and queue handling
- **Multiple Provider Support**: Easy to switch or add backup providers

## Configuration Changes

### Before (Microsoft Graph)
```env
MAIL_MAILER=microsoft-graph
MICROSOFT_GRAPH_CLIENT_ID=your-azure-client-id
MICROSOFT_GRAPH_CLIENT_SECRET=your-azure-client-secret
MICROSOFT_GRAPH_TENANT_ID=your-azure-tenant-id
MICROSOFT_GRAPH_REDIRECT_URI=http://localhost:8000/oauth/callback
MICROSOFT_GRAPH_SCOPES="User.Read Mail.Read Calendars.Read Calendars.Write Mail.Send"
MAIL_FROM_ADDRESS="apps@mitra.mw"
MAIL_FROM_NAME="Mitra HR"
```

### After (SMTP Gateway)
```env
MAIL_MAILER=smtp
MAIL_HOST=localhost
MAIL_PORT=2526
MAIL_USERNAME=admin
MAIL_PASSWORD=admin123
MAIL_ENCRYPTION=none
MAIL_FROM_ADDRESS="apps@mitra.mw"
MAIL_FROM_NAME="Mitra HR"
```

## Gateway Configuration

The SMTP Gateway is configured to automatically route emails from `@mitra.mw` domain to Microsoft 365:

```json
{
  "routing": {
    "routes": {
      "mitra.mw": "smtp://apps%40mitra.mw:YOUR_MITRA_PASSWORD@smtp.office365.com:587"
    }
  }
}
```

## Setup Steps

### 1. Update Microsoft 365 Authentication
Since we're switching from OAuth to SMTP, you need to enable "App Passwords" for the `apps@mitra.mw` account:

1. Sign in to Microsoft 365 admin center
2. Go to Azure Active Directory
3. Navigate to the `apps@mitra.mw` user
4. Enable "Per-user MFA" if not already enabled
5. Generate an "App Password" for SMTP access

### 2. Update Gateway Configuration
Edit the `config-enterprise.json` file and replace the placeholder password:

```json
"mitra.mw": "smtp://apps%40mitra.mw:YOUR_APP_PASSWORD@smtp.office365.com:587"
```

### 3. Update Application Configuration
Replace your Microsoft Graph configuration with SMTP settings:

**Laravel (.env)**
```env
MAIL_MAILER=smtp
MAIL_HOST=localhost
MAIL_PORT=2526
MAIL_USERNAME=admin
MAIL_PASSWORD=admin123
MAIL_ENCRYPTION=none
MAIL_FROM_ADDRESS="apps@mitra.mw"
MAIL_FROM_NAME="Mitra HR"
```

**Node.js (nodemailer)**
```javascript
const nodemailer = require('nodemailer');

const transporter = nodemailer.createTransporter({
  host: 'localhost',
  port: 2526,
  secure: false, // true for 465, false for other ports
  auth: {
    user: 'admin',
    pass: 'admin123'
  }
});

const mailOptions = {
  from: '"Mitra HR" <apps@mitra.mw>',
  to: 'recipient@example.com',
  subject: 'Test Email',
  text: 'Hello from SMTP Gateway!',
  html: '<b>Hello from SMTP Gateway!</b>'
};
```

**Python (smtplib)**
```python
import smtplib
from email.mime.text import MIMEText
from email.mime.multipart import MIMEMultipart

def send_email(to_email, subject, body):
    msg = MIMEMultipart()
    msg['From'] = '"Mitra HR" <apps@mitra.mw>'
    msg['To'] = to_email
    msg['Subject'] = subject
    
    msg.attach(MIMEText(body, 'plain'))
    
    server = smtplib.SMTP('localhost', 2526)
    server.login('admin', 'admin123')
    text = msg.as_string()
    server.sendmail('apps@mitra.mw', to_email, text)
    server.quit()
```

### 4. Test the Integration
Use our test script to verify the setup:

```bash
python quick-test.py
```

Enter:
- Username: `admin`
- Password: `admin123`
- Recipient: `test@example.com`
- From: Will automatically use `apps@mitra.mw` due to routing configuration

## Advanced Features

### 1. Multiple Sender Accounts
You can configure multiple Microsoft 365 accounts:

```json
"routing": {
  "routes": {
    "mitra.mw": "smtp://apps%40mitra.mw:password1@smtp.office365.com:587",
    "hr.mitra.mw": "smtp://hr%40mitra.mw:password2@smtp.office365.com:587",
    "support.mitra.mw": "smtp://support%40mitra.mw:password3@smtp.office365.com:587"
  }
}
```

### 2. Backup Routing
Configure backup SMTP servers:

```json
"routing": {
  "routes": {
    "mitra.mw": [
      "smtp://apps%40mitra.mw:password@smtp.office365.com:587",
      "smtp://backup@sendgrid.net:587"
    ]
  }
}
```

### 3. Rate Limiting
The gateway automatically handles Microsoft 365's sending limits:

```json
"rate_limiting": {
  "enabled": true,
  "messages_per_minute": 30,
  "messages_per_hour": 300,
  "connections_per_minute": 10
}
```

## Monitoring and Debugging

### 1. Gateway Dashboard
Access the monitoring dashboard at: http://localhost:8085

### 2. Logs
Monitor real-time logs for email delivery status:

```bash
# Watch logs in real-time
tail -f logs/smtp-gateway.log
```

### 3. Queue Status
Check queue status for any failed emails:

```bash
# Check queue via API
curl http://localhost:8085/api/queue/status
```

## Troubleshooting

### Common Issues

1. **Authentication Errors**
   - Ensure App Password is generated correctly
   - Check if MFA is enabled for the account
   - Verify the password in the routing configuration

2. **Delivery Failures**
   - Check Microsoft 365 SMTP settings
   - Verify domain routing configuration
   - Review logs for specific error messages

3. **Rate Limiting**
   - Microsoft 365 has sending limits (300 emails/hour)
   - Gateway will automatically queue and retry
   - Monitor dashboard for queue status

### Testing Commands

```bash
# Test authentication
python test-smtp.py --to test@example.com --test auth

# Test all functionality
python test-smtp.py --to test@example.com --test all

# Quick interactive test
python quick-test.py
```

## Migration Checklist

- [ ] Generate App Password for `apps@mitra.mw`
- [ ] Update gateway configuration with correct password
- [ ] Update application SMTP settings
- [ ] Remove Microsoft Graph dependencies
- [ ] Test email sending functionality
- [ ] Monitor gateway dashboard
- [ ] Update deployment configurations
- [ ] Document new SMTP settings for team

## Support

For issues or questions:
1. Check the gateway dashboard at http://localhost:8085
2. Review logs for error messages
3. Test with the provided test scripts
4. Verify Microsoft 365 account settings

The SMTP Gateway provides a more reliable and maintainable solution compared to Microsoft Graph API integration.
