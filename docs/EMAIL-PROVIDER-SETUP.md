# 📧 Real Email Provider Configuration Guide

## 🎯 Quick Setup for Popular Email Providers

### 1. Gmail (Most Common)

#### Step 1: Enable App Passwords
1. Go to https://myaccount.google.com/
2. Click "Security" → "2-Step Verification" (enable if not already)
3. Click "App passwords"
4. Generate a password for "Mail"
5. Use this 16-character password (not your regular password)

#### Step 2: Update Configuration
```json
{
  "routing": {
    "default_relay": "smtp://your-email@gmail.com:your-app-password@smtp.gmail.com:587",
    "routes": {
      "gmail.com": "smtp://your-email@gmail.com:your-app-password@smtp.gmail.com:587"
    }
  }
}
```

**Example:**
```json
"default_relay": "smtp://testuser@gmail.com:abcd1234efgh5678@smtp.gmail.com:587"
```

### 2. Microsoft Outlook/Hotmail

#### Configuration:
```json
{
  "routing": {
    "default_relay": "smtp://your-email@outlook.com:your-password@smtp-mail.outlook.com:587",
    "routes": {
      "outlook.com": "smtp://your-email@outlook.com:your-password@smtp-mail.outlook.com:587",
      "hotmail.com": "smtp://your-email@hotmail.com:your-password@smtp-mail.outlook.com:587"
    }
  }
}
```

### 3. SendGrid (Professional Service)

#### Step 1: Get API Key
1. Sign up at https://sendgrid.com/
2. Go to Settings → API Keys
3. Create new API key with "Mail Send" permissions

#### Step 2: Configuration:
```json
{
  "routing": {
    "default_relay": "smtp://apikey:SG.your-api-key-here@smtp.sendgrid.net:587"
  }
}
```

### 4. Amazon SES

#### Configuration:
```json
{
  "routing": {
    "default_relay": "smtp://AKIAIOSFODNN7EXAMPLE:wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY@email-smtp.us-east-1.amazonaws.com:587"
  }
}
```

### 5. Mailgun

#### Configuration:
```json
{
  "routing": {
    "default_relay": "smtp://postmaster@your-domain.mailgun.org:your-password@smtp.mailgun.org:587"
  }
}
```

## 🧪 Testing Steps

### Step 1: Update Configuration
1. Copy `config-enterprise.json` to `config-test.json`
2. Update the routing section with your provider details
3. Set logging to DEBUG for detailed output:
   ```json
   "logging": {
     "level": "DEBUG",
     "format": "json",
     "output": "stdout"
   }
   ```

### Step 2: Start SMTP Gateway
```bash
.\smtp-gateway.exe -config config-test.json -gui-port 8085
```

### Step 3: Run Tests

#### Quick Interactive Test:
```bash
python quick-test.py
```

#### Automated Test:
```bash
python test-smtp.py --to your-real-email@gmail.com --test simple
```

#### Full Test Suite:
```bash
python test-smtp.py --to your-real-email@gmail.com --test all
```

### Step 4: Monitor Results
- Web Interface: http://localhost:8085/monitoring
- Check your email inbox for test messages
- Watch terminal logs for detailed SMTP communication

## 🔧 Troubleshooting

### Gmail Issues
- **Error: "Username and Password not accepted"**
  - Ensure 2FA is enabled
  - Use App Password, not regular password
  - Check that less secure apps is enabled (if not using app password)

### Outlook Issues
- **Error: "Authentication failed"**
  - Try enabling "Less secure app access"
  - Use app-specific password if 2FA is enabled

### SendGrid Issues
- **Error: "Authentication failed"**
  - Ensure API key has "Mail Send" permissions
  - Use exactly "apikey" as username
  - Check API key is not expired

### General Issues
- **Connection timeout**: Check internet connection and provider SMTP settings
- **Port blocked**: Try alternative ports (465 for SSL, 587 for TLS)
- **Rate limiting**: Provider may limit emails per hour

## 📊 Expected Test Results

### Successful Setup Indicators:
1. ✅ SMTP gateway connects to provider
2. ✅ Authentication succeeds
3. ✅ Test emails appear in your inbox
4. ✅ Logs show successful delivery
5. ✅ Web interface shows updated statistics

### Sample Success Log:
```
{"level":"info","msg":"Connected to SMTP relay","relay":"smtp.gmail.com:587"}
{"level":"info","msg":"Email sent successfully","to":"test@gmail.com","subject":"Test Email"}
```

## 🚀 Production Considerations

### Security:
- Use environment variables for credentials
- Enable TLS in production
- Regularly rotate API keys/passwords

### Performance:
- Monitor rate limits of your email provider
- Configure appropriate retry delays
- Set up proper error handling

### Monitoring:
- Set up alerts for failed deliveries
- Monitor queue sizes
- Track delivery rates and performance
