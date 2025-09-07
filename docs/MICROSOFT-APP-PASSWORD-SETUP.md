# Microsoft 365 App Password Setup Guide

## Step 1: Enable Multi-Factor Authentication (MFA)

1. Go to Microsoft 365 Admin Center: https://admin.microsoft.com/
2. Navigate to Users > Active users
3. Find and select `apps@mitra.mw`
4. Click on "Manage multifactor authentication"
5. Enable MFA for this account if not already enabled

## Step 2: Generate App Password

1. Sign in to Microsoft 365 as `apps@mitra.mw`
2. Go to Security settings: https://mysignins.microsoft.com/security-info
3. Click "Add sign-in method"
4. Select "App password"
5. Give it a name like "SMTP Gateway"
6. Copy the generated password (you'll only see it once!)

## Step 3: Alternative Method (Azure AD)

If the above doesn't work, try this method:

1. Go to Azure Active Directory admin center: https://aad.portal.azure.com/
2. Navigate to Users > All users
3. Find `apps@mitra.mw`
4. Click on "Authentication methods"
5. Add "App passwords" if available

## Step 4: Test the App Password

You can test the app password manually using:

```powershell
# Test SMTP connection to Microsoft 365
$credential = Get-Credential # Enter apps@mitra.mw and the app password
Send-MailMessage -To "test@example.com" -From "apps@mitra.mw" -Subject "Test" -Body "Test" -SmtpServer "smtp.office365.com" -Port 587 -UseSsl -Credential $credential
```

## Important Notes:

- App passwords are typically 16 characters long (e.g., "abcd efgh ijkl mnop")
- Remove spaces when using in configuration
- The username should be the full email: apps@mitra.mw
- Use port 587 with STARTTLS for Microsoft 365

## Troubleshooting:

If you can't generate app passwords:
1. MFA might not be enabled
2. Organization policy might block app passwords
3. You might need admin permissions
4. Modern authentication might be enforced (use OAuth instead)
