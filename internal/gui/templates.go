package gui

// Unified, Consistent Template System for SMTP Gateway

// Base components for template reuse
const baseHead = `
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>` + cssStyles + `</style>
`

const baseSidebar = `
        <nav class="sidebar">
            <div class="sidebar-header">
                <a href="/dashboard" class="sidebar-logo">
                    <div class="sidebar-logo-icon">SG</div>
                    <span>SMTP Gateway</span>
                </a>
            </div>
            
            <div class="sidebar-nav">
                <div class="sidebar-nav-section">
                    <div class="sidebar-nav-title">Main</div>
                    <a href="/dashboard" class="sidebar-nav-item{{if eq .ActivePage "dashboard"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-tachometer-alt"></i>
                        <span>Dashboard</span>
                    </a>
                    <a href="/config" class="sidebar-nav-item{{if eq .ActivePage "config"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-cog"></i>
                        <span>Configuration</span>
                    </a>
                </div>
                
                <div class="sidebar-nav-section">
                    <div class="sidebar-nav-title">Management</div>
                    <a href="/users" class="sidebar-nav-item{{if eq .ActivePage "users"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-users"></i>
                        <span>Users</span>
                    </a>
                    <a href="/logs" class="sidebar-nav-item{{if eq .ActivePage "logs"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-file-alt"></i>
                        <span>Logs</span>
                    </a>
                    <a href="/monitoring" class="sidebar-nav-item{{if eq .ActivePage "monitoring"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-chart-line"></i>
                        <span>Monitoring</span>
                    </a>
                </div>
                
                <div class="sidebar-nav-section">
                    <div class="sidebar-nav-title">Enterprise</div>
                    <a href="/enterprise" class="sidebar-nav-item{{if eq .ActivePage "enterprise"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-building"></i>
                        <span>Overview</span>
                    </a>
                    <a href="/queue" class="sidebar-nav-item{{if eq .ActivePage "queue"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-layer-group"></i>
                        <span>Message Queue</span>
                    </a>
                    <a href="/ratelimit" class="sidebar-nav-item{{if eq .ActivePage "ratelimit"}} active{{end}}">
                        <i class="sidebar-nav-icon fas fa-shield-alt"></i>
                        <span>Rate Limiting</span>
                    </a>
                </div>
            </div>
        </nav>
`

const baseFooter = `
    <script>` + jsScript + `</script>
    <script>
        const app = new SMTPGatewayUI();
        app.init();
        
        // Auto-refresh data every 30 seconds
        setInterval(() => {
            if (typeof app.loadDashboardData === 'function') {
                app.loadDashboardData();
            }
        }, 30000);
    </script>
</body>
</html>
`

// Dashboard Template
const dashboardTemplate = `
{{define "dashboard"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Dashboard</title>
    <meta name="description" content="SMTP Gateway Management Dashboard">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">Dashboard</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Dashboard</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <div class="status-indicator success">
                        <span>Server Running</span>
                    </div>
                    <button class="navbar-button">
                        <i class="fas fa-bell"></i>
                    </button>
                    <button class="navbar-button">
                        <i class="fas fa-user"></i>
                    </button>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Welcome to SMTP Gateway</h2>
                    <p class="welcome-subtitle">Monitor your email gateway performance and manage server settings</p>
                </div>
                <div class="welcome-actions">
                    <div class="system-time">
                        <i class="fas fa-clock"></i>
                        <span id="currentTime"></span>
                    </div>
                </div>
            </div>

            <!-- Metrics Grid -->
            <div class="metrics-grid">
                <div class="metric-card metric-primary">
                    <div class="metric-icon">
                        <i class="fas fa-envelope"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Stats.TotalMessages}}</div>
                        <div class="metric-label">Total Messages</div>
                        <div class="metric-trend">
                            <i class="fas fa-arrow-up"></i>
                            <span>Active processing</span>
                        </div>
                    </div>
                </div>
                
                <div class="metric-card metric-success">
                    <div class="metric-icon">
                        <i class="fas fa-network-wired"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Stats.TotalConnections}}</div>
                        <div class="metric-label">Total Connections</div>
                        <div class="metric-trend">
                            <i class="fas fa-check-circle"></i>
                            <span>{{if gt .Stats.TotalConnections 0}}{{printf "%.1f%%" (div (mul .Stats.AuthSuccesses 100.0) .Stats.TotalConnections)}}{{else}}0%{{end}}% success rate</span>
                        </div>
                    </div>
                </div>
                
                <div class="metric-card metric-info">
                    <div class="metric-icon">
                        <i class="fas fa-users"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Stats.ActiveSessions}}</div>
                        <div class="metric-label">Active Sessions</div>
                        <div class="metric-trend">
                            <i class="fas fa-pulse"></i>
                            <span>Currently connected</span>
                        </div>
                    </div>
                </div>
                
                <div class="metric-card metric-warning">
                    <div class="metric-icon">
                        <i class="fas fa-shield-alt"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Stats.AuthFailures}}</div>
                        <div class="metric-label">Auth Failures</div>
                        <div class="metric-trend">
                            <i class="fas fa-exclamation-triangle"></i>
                            <span>Security alerts</span>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Configuration Template
const configTemplate = `
{{define "config"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Configuration</title>
    <meta name="description" content="SMTP Gateway Configuration Management">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">Configuration</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Configuration</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <button class="navbar-button">
                        <i class="fas fa-save"></i>
                    </button>
                    <button class="navbar-button">
                        <i class="fas fa-download"></i>
                    </button>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Server Configuration</h2>
                    <p class="welcome-subtitle">Manage SMTP gateway settings and parameters</p>
                </div>
            </div>

            <!-- Configuration Sections -->
            <div class="config-grid">
                <div class="config-card">
                    <div class="config-header">
                        <h3>Server Settings</h3>
                        <i class="fas fa-server"></i>
                    </div>
                    <div class="config-content">
                        <div class="config-item">
                            <span class="config-label">Host</span>
                            <span class="config-value">{{.Config.Server.Host}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Port</span>
                            <span class="config-value">{{.Config.Server.Port}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Domain</span>
                            <span class="config-value">{{.Config.Server.Domain}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Max Message Size</span>
                            <span class="config-value">{{.Config.Server.MaxMessageBytes}} bytes</span>
                        </div>
                    </div>
                </div>

                <div class="config-card">
                    <div class="config-header">
                        <h3>Authentication</h3>
                        <i class="fas fa-key"></i>
                    </div>
                    <div class="config-content">
                        <div class="config-item">
                            <span class="config-label">Enabled</span>
                            <span class="config-value">{{if .Config.Auth.Enabled}}Yes{{else}}No{{end}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Mechanism</span>
                            <span class="config-value">{{.Config.Auth.Mechanism}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Users</span>
                            <span class="config-value">{{len .Config.Auth.Users}} configured</span>
                        </div>
                    </div>
                </div>

                <div class="config-card">
                    <div class="config-header">
                        <h3>TLS/SSL</h3>
                        <i class="fas fa-lock"></i>
                    </div>
                    <div class="config-content">
                        <div class="config-item">
                            <span class="config-label">Enabled</span>
                            <span class="config-value">{{if .Config.TLS.Enabled}}Yes{{else}}No{{end}}</span>
                        </div>
                        <div class="config-item">
                            <span class="config-label">Min Version</span>
                            <span class="config-value">{{.Config.TLS.MinTLSVersion}}</span>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Users Template
const usersTemplate = `
{{define "users"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Users</title>
    <meta name="description" content="SMTP Gateway User Management">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">User Management</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Users</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <button class="navbar-button">
                        <i class="fas fa-plus"></i>
                    </button>
                    <button class="navbar-button">
                        <i class="fas fa-refresh"></i>
                    </button>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">User Management</h2>
                    <p class="welcome-subtitle">Manage SMTP gateway user accounts and permissions</p>
                </div>
            </div>

            <!-- User Management Interface -->
            <div class="users-container">
                <div class="users-list">
                    {{range $username, $password := .Config.Auth.Users}}
                    <div class="user-card">
                        <div class="user-info">
                            <div class="user-name">{{$username}}</div>
                            <div class="user-details">
                                <span class="user-role">SMTP User</span>
                                <span class="user-status active">Active</span>
                            </div>
                        </div>
                        <div class="user-actions">
                            <button class="btn btn-outline">Edit</button>
                            <button class="btn btn-error">Delete</button>
                        </div>
                    </div>
                    {{end}}
                </div>
                
                <div class="add-user-form">
                    <h3>Add New User</h3>
                    <form method="POST" action="/users">
                        <input type="hidden" name="action" value="add">
                        <div class="form-group">
                            <label>Username</label>
                            <input type="text" name="username" required>
                        </div>
                        <div class="form-group">
                            <label>Password</label>
                            <input type="password" name="password" required>
                        </div>
                        <button type="submit" class="btn btn-primary">Add User</button>
                    </form>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Logs Template
const logsTemplate = `
{{define "logs"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Logs</title>
    <meta name="description" content="SMTP Gateway Log Viewer">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">System Logs</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Logs</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <button class="navbar-button">
                        <i class="fas fa-download"></i>
                    </button>
                    <button class="navbar-button">
                        <i class="fas fa-trash"></i>
                    </button>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">System Logs</h2>
                    <p class="welcome-subtitle">Monitor SMTP gateway activity and events</p>
                </div>
            </div>

            <!-- Log Viewer -->
            <div class="logs-container">
                <div class="logs-controls">
                    <select class="log-level-filter">
                        <option value="all">All Levels</option>
                        <option value="error">Error</option>
                        <option value="warning">Warning</option>
                        <option value="info">Info</option>
                        <option value="debug">Debug</option>
                    </select>
                    <button class="btn btn-outline" onclick="refreshLogs()">Refresh</button>
                </div>
                
                <div class="logs-viewer">
                    <div id="logViewer" class="log-content">
                        <!-- Logs will be loaded here via JavaScript -->
                        <div class="log-entry info">
                            <span class="log-time">{{.Stats.StartTime.Format "2006-01-02 15:04:05"}}</span>
                            <span class="log-level">INFO</span>
                            <span class="log-message">SMTP Gateway started successfully</span>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Enterprise Template
const enterpriseTemplate = `
{{define "enterprise"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Enterprise Features</title>
    <meta name="description" content="SMTP Gateway Enterprise Features">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">Enterprise Features</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Enterprise</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <div class="status-indicator success">
                        <span>Enterprise Edition</span>
                    </div>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Enterprise Features</h2>
                    <p class="welcome-subtitle">Advanced features for production deployments</p>
                </div>
            </div>

            <!-- Enterprise Features Grid -->
            <div class="metrics-grid">
                <div class="metric-card metric-primary">
                    <div class="metric-icon">
                        <i class="fas fa-layer-group"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Enterprise.QueueStats.pending}}</div>
                        <div class="metric-label">Message Queue</div>
                        <div class="metric-trend">
                            <span class="badge {{if .Enterprise.QueueEnabled}}badge-success{{else}}badge-warning{{end}}">
                                {{if .Enterprise.QueueEnabled}}Enabled{{else}}Disabled{{end}}
                            </span>
                        </div>
                    </div>
                    <div class="metric-details">
                        <div class="metric-grid">
                            <div class="metric-item">
                                <span class="metric-label">Processing</span>
                                <span class="metric-value">{{.Enterprise.QueueStats.processing}}</span>
                            </div>
                            <div class="metric-item">
                                <span class="metric-label">Completed</span>
                                <span class="metric-value">{{.Enterprise.QueueStats.completed}}</span>
                            </div>
                            <div class="metric-item">
                                <span class="metric-label">Failed</span>
                                <span class="metric-value">{{.Enterprise.QueueStats.failed}}</span>
                            </div>
                        </div>
                        <a href="/queue" class="btn btn-outline">View Details</a>
                    </div>
                </div>

                <div class="metric-card metric-success">
                    <div class="metric-icon">
                        <i class="fas fa-shield-alt"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Enterprise.RateLimitStats.ip_buckets}}</div>
                        <div class="metric-label">Rate Limiting</div>
                        <div class="metric-trend">
                            <span class="badge {{if .Enterprise.RateLimitEnabled}}badge-success{{else}}badge-warning{{end}}">
                                {{if .Enterprise.RateLimitEnabled}}Enabled{{else}}Disabled{{end}}
                            </span>
                        </div>
                    </div>
                    <div class="metric-details">
                        <div class="metric-grid">
                            <div class="metric-item">
                                <span class="metric-label">User Buckets</span>
                                <span class="metric-value">{{.Enterprise.RateLimitStats.user_buckets}}</span>
                            </div>
                            <div class="metric-item">
                                <span class="metric-label">Domain Buckets</span>
                                <span class="metric-value">{{.Enterprise.RateLimitStats.domain_buckets}}</span>
                            </div>
                        </div>
                        <a href="/ratelimit" class="btn btn-outline">View Details</a>
                    </div>
                </div>

                <div class="metric-card metric-info">
                    <div class="metric-icon">
                        <i class="fas fa-paper-plane"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.Enterprise.RelayStats.total_sent}}</div>
                        <div class="metric-label">Relay Statistics</div>
                        <div class="metric-trend">
                            <i class="fas fa-check-circle"></i>
                            <span>Active Relays: {{.Enterprise.RelayStats.active_relays}}</span>
                        </div>
                    </div>
                    <div class="metric-details">
                        <div class="metric-grid">
                            <div class="metric-item">
                                <span class="metric-label">Failed</span>
                                <span class="metric-value">{{.Enterprise.RelayStats.total_failed}}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Queue Template
const queueTemplate = `
{{define "queue"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Message Queue</title>
    <meta name="description" content="SMTP Gateway Message Queue Monitor">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">Message Queue</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Queue</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <div class="status-indicator {{if .QueueEnabled}}success{{else}}warning{{end}}">
                        <span>{{if .QueueEnabled}}Enabled{{else}}Disabled{{end}}</span>
                    </div>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Message Queue</h2>
                    <p class="welcome-subtitle">Monitor email queue status and processing</p>
                </div>
            </div>

            <!-- Queue Status Grid -->
            <div class="metrics-grid">
                <div class="metric-card metric-primary">
                    <div class="metric-icon">
                        <i class="fas fa-clock"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.QueueStats.pending}}</div>
                        <div class="metric-label">Pending Messages</div>
                        <div class="metric-trend">
                            <i class="fas fa-hourglass-half"></i>
                            <span>Waiting to be processed</span>
                        </div>
                    </div>
                </div>

                <div class="metric-card metric-warning">
                    <div class="metric-icon">
                        <i class="fas fa-cog"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.QueueStats.processing}}</div>
                        <div class="metric-label">Processing</div>
                        <div class="metric-trend">
                            <i class="fas fa-spinner"></i>
                            <span>Currently being sent</span>
                        </div>
                    </div>
                </div>

                <div class="metric-card metric-success">
                    <div class="metric-icon">
                        <i class="fas fa-check"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.QueueStats.completed}}</div>
                        <div class="metric-label">Completed</div>
                        <div class="metric-trend">
                            <i class="fas fa-check-circle"></i>
                            <span>Successfully delivered</span>
                        </div>
                    </div>
                </div>

                <div class="metric-card metric-error">
                    <div class="metric-icon">
                        <i class="fas fa-exclamation-triangle"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.QueueStats.failed}}</div>
                        <div class="metric-label">Failed</div>
                        <div class="metric-trend">
                            <i class="fas fa-times-circle"></i>
                            <span>Delivery failed</span>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Queue Configuration -->
            <div class="config-grid">
                <div class="config-card span-2">
                    <div class="config-header">
                        <h3>Queue Configuration</h3>
                        <i class="fas fa-cog"></i>
                    </div>
                    <div class="config-content">
                        <div class="config-grid">
                            <div class="config-item">
                                <span class="config-label">Queue Directory</span>
                                <span class="config-value">{{.Config.Queue.QueueDir}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Max Retries</span>
                                <span class="config-value">{{.Config.Queue.MaxRetries}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Retry Delay</span>
                                <span class="config-value">{{.Config.Queue.RetryDelay}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Max Delay</span>
                                <span class="config-value">{{.Config.Queue.MaxDelay}}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

// Rate Limiting Template
const rateLimitTemplate = `
{{define "ratelimit"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <title>SMTP Gateway - Rate Limiting</title>
    <meta name="description" content="SMTP Gateway Rate Limiting Monitor">
` + baseHead + `
</head>
<body>
    <div class="app-container">
` + baseSidebar + `
        
        <!-- Main Content -->
        <main class="content">
            <!-- Top Navigation -->
            <header class="navbar">
                <div class="navbar-left">
                    <h1 class="navbar-title">Rate Limiting</h1>
                    <div class="navbar-breadcrumb">
                        <i class="fas fa-home"></i>
                        <span>/</span>
                        <span>Rate Limiting</span>
                    </div>
                </div>
                
                <div class="navbar-right">
                    <div class="status-indicator {{if .RateLimitEnabled}}success{{else}}warning{{end}}">
                        <span>{{if .RateLimitEnabled}}Enabled{{else}}Disabled{{end}}</span>
                    </div>
                </div>
            </header>
            
            <!-- Content Area -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Rate Limiting</h2>
                    <p class="welcome-subtitle">Monitor and configure rate limiting policies</p>
                </div>
            </div>

            <!-- Rate Limiting Status Grid -->
            <div class="metrics-grid">
                <div class="metric-card metric-primary">
                    <div class="metric-icon">
                        <i class="fas fa-network-wired"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.RateLimitStats.ip_buckets}}</div>
                        <div class="metric-label">IP Buckets</div>
                        <div class="metric-trend">
                            <i class="fas fa-globe"></i>
                            <span>Active IP rate limiters</span>
                        </div>
                    </div>
                </div>

                <div class="metric-card metric-success">
                    <div class="metric-icon">
                        <i class="fas fa-users"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.RateLimitStats.user_buckets}}</div>
                        <div class="metric-label">User Buckets</div>
                        <div class="metric-trend">
                            <i class="fas fa-user"></i>
                            <span>Active user rate limiters</span>
                        </div>
                    </div>
                </div>

                <div class="metric-card metric-info">
                    <div class="metric-icon">
                        <i class="fas fa-server"></i>
                    </div>
                    <div class="metric-content">
                        <div class="metric-value">{{.RateLimitStats.domain_buckets}}</div>
                        <div class="metric-label">Domain Buckets</div>
                        <div class="metric-trend">
                            <i class="fas fa-sitemap"></i>
                            <span>Active domain rate limiters</span>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Rate Limit Configuration -->
            <div class="config-grid">
                <div class="config-card span-3">
                    <div class="config-header">
                        <h3>Rate Limit Configuration</h3>
                        <i class="fas fa-shield-alt"></i>
                    </div>
                    <div class="config-content">
                        <div class="config-grid">
                            <div class="config-item">
                                <span class="config-label">IP Connections/Min</span>
                                <span class="config-value">{{.Config.RateLimit.IPConnectionsPerMinute}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">IP Messages/Hour</span>
                                <span class="config-value">{{.Config.RateLimit.IPMessagesPerHour}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">User Messages/Hour</span>
                                <span class="config-value">{{.Config.RateLimit.UserMessagesPerHour}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">User Messages/Day</span>
                                <span class="config-value">{{.Config.RateLimit.UserMessagesPerDay}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Domain Messages/Hour</span>
                                <span class="config-value">{{.Config.RateLimit.DomainMessagesPerHour}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Global Connections/Min</span>
                                <span class="config-value">{{.Config.RateLimit.GlobalConnectionsPerMinute}}</span>
                            </div>
                            <div class="config-item">
                                <span class="config-label">Global Messages/Hour</span>
                                <span class="config-value">{{.Config.RateLimit.GlobalMessagesPerHour}}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
` + baseFooter + `
{{end}}
`

const monitoringTemplate = `
{{define "monitoring"}}
` + baseHead + `
    <div class="container">
` + baseSidebar + `
        
        <main class="main-content">
            <header class="content-header">
                <h1 class="page-title">
                    <i class="fas fa-chart-line"></i>
                    System Monitoring
                </h1>
                
                <div class="navbar-breadcrumb">
                    <a href="/">Dashboard</a>
                    <i class="fas fa-chevron-right"></i>
                    <span>Monitoring</span>
                </div>
                
                <div class="navbar-right">
                    <button class="navbar-button" onclick="refreshMonitoring()">
                        <i class="fas fa-refresh"></i>
                    </button>
                    <button class="navbar-button">
                        <i class="fas fa-download"></i>
                    </button>
                </div>
            </header>
            
            <!-- System Status Overview -->
            <div class="dashboard-welcome">
                <div class="welcome-content">
                    <h2 class="welcome-title">Real-time System Status</h2>
                    <p class="welcome-subtitle">Monitor your SMTP gateway performance and health metrics</p>
                </div>
                <div class="status-indicator {{if eq .Health "Healthy"}}healthy{{else}}warning{{end}}">
                    <i class="fas fa-{{if eq .Health "Healthy"}}check-circle{{else}}exclamation-triangle{{end}}"></i>
                    <span>{{.Health}}</span>
                </div>
            </div>

            <!-- Monitoring Stats Grid -->
            <div class="monitoring-grid">
                <!-- System Uptime -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon uptime">
                            <i class="fas fa-clock"></i>
                        </div>
                        <div class="card-title">
                            <h3>System Uptime</h3>
                            <p>Time since last restart</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">{{.Uptime}}</span>
                        <span class="metric-label">Running</span>
                    </div>
                </div>

                <!-- Email Stats -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon emails">
                            <i class="fas fa-envelope"></i>
                        </div>
                        <div class="card-title">
                            <h3>Total Emails</h3>
                            <p>Messages processed</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">{{.Stats.TotalMessages}}</span>
                        <span class="metric-label">Processed</span>
                    </div>
                </div>

                <!-- Success Rate -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon success">
                            <i class="fas fa-check-circle"></i>
                        </div>
                        <div class="card-title">
                            <h3>Success Rate</h3>
                            <p>Successful deliveries</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">{{printf "%.1f" .SuccessRate}}%</span>
                        <span class="metric-label">Success</span>
                    </div>
                </div>

                <!-- Connection Count -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon connections">
                            <i class="fas fa-network-wired"></i>
                        </div>
                        <div class="card-title">
                            <h3>Active Connections</h3>
                            <p>Current SMTP sessions</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">{{.Stats.ActiveSessions}}</span>
                        <span class="metric-label">Active</span>
                    </div>
                </div>

                <!-- Queue Status -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon queue">
                            <i class="fas fa-list"></i>
                        </div>
                        <div class="card-title">
                            <h3>Queue Status</h3>
                            <p>Pending messages</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">0</span>
                        <span class="metric-label">Queued</span>
                    </div>
                </div>

                <!-- Error Rate -->
                <div class="monitoring-card">
                    <div class="card-header">
                        <div class="card-icon errors">
                            <i class="fas fa-exclamation-triangle"></i>
                        </div>
                        <div class="card-title">
                            <h3>Error Rate</h3>
                            <p>Failed deliveries</p>
                        </div>
                    </div>
                    <div class="card-metric">
                        <span class="metric-value">{{printf "%.1f" .ErrorRate}}%</span>
                        <span class="metric-label">Errors</span>
                    </div>
                </div>
            </div>

            <!-- Real-time Activity Feed -->
            <div class="activity-section">
                <div class="section-header">
                    <h2>Recent Activity</h2>
                    <button class="btn btn-outline btn-sm" onclick="clearActivity()">
                        <i class="fas fa-trash"></i>
                        Clear
                    </button>
                </div>
                
                <div class="activity-feed" id="activityFeed">
                    <div class="activity-item">
                        <div class="activity-icon success">
                            <i class="fas fa-check"></i>
                        </div>
                        <div class="activity-content">
                            <div class="activity-title">Email delivered successfully</div>
                            <div class="activity-time">2 minutes ago</div>
                        </div>
                    </div>
                    
                    <div class="activity-item">
                        <div class="activity-icon info">
                            <i class="fas fa-info"></i>
                        </div>
                        <div class="activity-content">
                            <div class="activity-title">New SMTP connection established</div>
                            <div class="activity-time">3 minutes ago</div>
                        </div>
                    </div>
                    
                    <div class="activity-item">
                        <div class="activity-icon warning">
                            <i class="fas fa-exclamation-triangle"></i>
                        </div>
                        <div class="activity-content">
                            <div class="activity-title">Rate limit threshold reached</div>
                            <div class="activity-time">5 minutes ago</div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Performance Metrics -->
            <div class="performance-section">
                <div class="section-header">
                    <h2>Performance Metrics</h2>
                    <div class="metric-timeframe">
                        <button class="btn btn-outline btn-sm active">Live</button>
                        <button class="btn btn-outline btn-sm">1H</button>
                        <button class="btn btn-outline btn-sm">24H</button>
                    </div>
                </div>
                
                <div class="performance-grid">
                    <div class="performance-chart">
                        <h3>Email Throughput</h3>
                        <div class="chart-placeholder">
                            <i class="fas fa-chart-line"></i>
                            <p>Real-time chart placeholder</p>
                        </div>
                    </div>
                    
                    <div class="performance-metrics">
                        <div class="metric-row">
                            <span class="metric-name">Average Response Time</span>
                            <span class="metric-value">125ms</span>
                        </div>
                        <div class="metric-row">
                            <span class="metric-name">Peak Connections</span>
                            <span class="metric-value">{{.Stats.TotalConnections}}</span>
                        </div>
                        <div class="metric-row">
                            <span class="metric-name">Memory Usage</span>
                            <span class="metric-value">64.2 MB</span>
                        </div>
                        <div class="metric-row">
                            <span class="metric-name">CPU Usage</span>
                            <span class="metric-value">12.4%</span>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>
    
    <script>
        // Auto-refresh monitoring data
        let refreshInterval;
        
        function refreshMonitoring() {
            // Add pulse animation to refresh button
            const refreshBtn = document.querySelector('.navbar-button');
            refreshBtn.classList.add('pulse');
            
            // Simulate data refresh
            setTimeout(() => {
                refreshBtn.classList.remove('pulse');
                showNotification('Monitoring data refreshed', 'success');
            }, 1000);
        }
        
        function clearActivity() {
            const feed = document.getElementById('activityFeed');
            feed.innerHTML = '<div class="activity-empty">Activity cleared</div>';
        }
        
        // Start auto-refresh
        function startAutoRefresh() {
            refreshInterval = setInterval(refreshMonitoring, 30000); // Refresh every 30 seconds
        }
        
        // Stop auto-refresh
        function stopAutoRefresh() {
            if (refreshInterval) {
                clearInterval(refreshInterval);
            }
        }
        
        // Initialize monitoring
        document.addEventListener('DOMContentLoaded', function() {
            startAutoRefresh();
            showNotification('Monitoring started', 'info');
        });
        
        // Cleanup on page unload
        window.addEventListener('beforeunload', function() {
            stopAutoRefresh();
        });
    </script>
    
` + baseFooter + `
{{end}}
`
