package gui

// Professional CSS Styles for SMTP Gateway - No External Dependencies
const cssStyles = `
/* Professional SMTP Gateway Styles - Self Contained */

/* Custom CSS Variables for advanced theming */
:root {
  --sidebar-width: 16rem;
  --navbar-height: 4rem;
  
  /* Modern Color Palette */
  --primary-50: #eff6ff;
  --primary-100: #dbeafe;
  --primary-500: #3b82f6;
  --primary-600: #2563eb;
  --primary-700: #1d4ed8;
  --primary-900: #1e3a8a;
  
  --success-50: #ecfdf5;
  --success-500: #10b981;
  --success-600: #059669;
  
  --warning-50: #fffbeb;
  --warning-500: #f59e0b;
  --warning-600: #d97706;
  
  --error-50: #fef2f2;
  --error-500: #ef4444;
  --error-600: #dc2626;
  
  --gray-50: #f9fafb;
  --gray-100: #f3f4f6;
  --gray-200: #e5e7eb;
  --gray-300: #d1d5db;
  --gray-400: #9ca3af;
  --gray-500: #6b7280;
  --gray-600: #4b5563;
  --gray-700: #374151;
  --gray-800: #1f2937;
  --gray-900: #111827;
  
  /* Advanced Gradients */
  --primary-gradient: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  --success-gradient: linear-gradient(135deg, #84fab0 0%, #8fd3f4 100%);
  --warning-gradient: linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%);
  --error-gradient: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%);
  --glass-gradient: linear-gradient(135deg, rgba(255, 255, 255, 0.1), rgba(255, 255, 255, 0.05));
  
  /* Modern Shadows */
  --shadow-xs: 0 1px 2px 0 rgba(0, 0, 0, 0.05);
  --shadow-sm: 0 1px 3px 0 rgba(0, 0, 0, 0.1), 0 1px 2px 0 rgba(0, 0, 0, 0.06);
  --shadow-md: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
  --shadow-lg: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
  --shadow-xl: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
  --shadow-2xl: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
  
  /* Advanced Animations */
  --transition-fast: all 0.15s cubic-bezier(0.4, 0, 0.2, 1);
  --transition-normal: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  --transition-slow: all 0.5s cubic-bezier(0.4, 0, 0.2, 1);
  --spring: cubic-bezier(0.68, -0.55, 0.265, 1.55);
}

/* Base Styles - Modern Foundation */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

*::before,
*::after {
  box-sizing: border-box;
}

body {
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  font-weight: 400;
  font-size: 16px;
  line-height: 1.6;
  background: var(--primary-gradient);
  color: var(--gray-900);
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-rendering: optimizeLegibility;
  min-height: 100vh;
  overflow-x: hidden;
}

/* Professional Glass Morphism Effect - Enhanced */
.glass-card {
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 16px;
  box-shadow: var(--shadow-xl);
  transition: var(--transition-normal);
}

.glass-card:hover {
  background: rgba(255, 255, 255, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: var(--shadow-2xl);
  transform: translateY(-2px);
}

/* Enhanced Layout Structure */
.app-container {
  display: flex;
  min-height: 100vh;
  background: var(--primary-gradient);
  position: relative;
  overflow: hidden;
}

.app-container::before {
  content: '';
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: 
    radial-gradient(circle at 20% 50%, rgba(120, 119, 198, 0.3), transparent 50%),
    radial-gradient(circle at 80% 20%, rgba(255, 119, 198, 0.3), transparent 50%),
    radial-gradient(circle at 40% 80%, rgba(120, 219, 255, 0.3), transparent 50%);
  animation: float 6s ease-in-out infinite;
  z-index: -1;
}

@keyframes float {
  0%, 100% { transform: translate(0px, 0px) rotate(0deg); }
  33% { transform: translate(30px, -50px) rotate(120deg); }
  66% { transform: translate(-20px, 20px) rotate(240deg); }
}

/* Enhanced Professional Sidebar */
.sidebar {
  position: fixed;
  left: 0;
  top: 0;
  width: var(--sidebar-width);
  height: 100vh;
  background: linear-gradient(180deg, 
    rgba(15, 23, 42, 0.95) 0%, 
    rgba(30, 41, 59, 0.95) 50%, 
    rgba(51, 65, 85, 0.95) 100%);
  backdrop-filter: blur(24px);
  border-right: 1px solid rgba(255, 255, 255, 0.12);
  z-index: 40;
  transition: var(--transition-normal);
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: #475569 transparent;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
}

.sidebar::-webkit-scrollbar {
  width: 6px;
}

.sidebar::-webkit-scrollbar-track {
  background: transparent;
}

.sidebar::-webkit-scrollbar-thumb {
  background: rgba(71, 85, 105, 0.5);
  border-radius: 3px;
}

.sidebar::-webkit-scrollbar-thumb:hover {
  background: rgba(100, 116, 139, 0.7);
}

.sidebar-header {
  padding: 2rem 1.5rem 1.5rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(15, 23, 42, 0.5);
}

.sidebar-logo {
  display: flex;
  align-items: center;
  gap: 1rem;
  color: white;
  text-decoration: none;
  font-weight: 700;
  font-size: 1.25rem;
  transition: var(--transition-normal);
  position: relative;
}

.sidebar-logo:hover {
  transform: translateY(-2px);
}

.sidebar-logo::before {
  content: '';
  position: absolute;
  top: -4px;
  left: -4px;
  right: -4px;
  bottom: -4px;
  background: var(--glass-gradient);
  border-radius: 16px;
  opacity: 0;
  transition: var(--transition-normal);
  z-index: -1;
}

.sidebar-logo:hover::before {
  opacity: 1;
}

.sidebar-logo-icon {
  width: 2.5rem;
  height: 2.5rem;
  background: var(--primary-gradient);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: bold;
  font-size: 1rem;
  box-shadow: var(--shadow-lg);
  position: relative;
  overflow: hidden;
}

.sidebar-logo-icon::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  transition: var(--transition-slow);
}

.sidebar-logo:hover .sidebar-logo-icon::before {
  left: 100%;
}

.sidebar-nav {
  padding: 1.5rem 0;
}

.sidebar-nav-section {
  margin-bottom: 2.5rem;
}

.sidebar-nav-title {
  color: #94a3b8;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  padding: 0 1.5rem;
  margin-bottom: 0.75rem;
  position: relative;
}

.sidebar-nav-title::after {
  content: '';
  position: absolute;
  bottom: -4px;
  left: 1.5rem;
  right: 1.5rem;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(148, 163, 184, 0.3), transparent);
}

.sidebar-nav-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.875rem 1.5rem;
  margin: 0.25rem 0.75rem;
  border-radius: 12px;
  color: #cbd5e1;
  text-decoration: none;
  font-weight: 500;
  transition: var(--transition-normal);
  position: relative;
  overflow: hidden;
}

.sidebar-nav-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: var(--glass-gradient);
  transition: var(--transition-normal);
  z-index: -1;
}

.sidebar-nav-item:hover {
  background: rgba(255, 255, 255, 0.15);
  color: white;
  transform: translateX(4px);
  box-shadow: var(--shadow-md);
}

.sidebar-nav-item:hover::before {
  left: 0;
}

.sidebar-nav-item.active {
  background: var(--primary-gradient);
  color: white;
  box-shadow: var(--shadow-lg);
  transform: translateX(4px);
}

.sidebar-nav-item.active::after {
  content: '';
  position: absolute;
  top: 50%;
  left: -2px;
  width: 4px;
  height: 20px;
  background: white;
  border-radius: 0 2px 2px 0;
  transform: translateY(-50%);
  box-shadow: var(--shadow-sm);
}

.sidebar-nav-icon {
  width: 1.25rem;
  height: 1.25rem;
  transition: var(--transition-normal);
}

.sidebar-nav-item:hover .sidebar-nav-icon,
.sidebar-nav-item.active .sidebar-nav-icon {
  transform: scale(1.1);
}

.sidebar-nav-item.active::before {
  content: '';
  position: absolute;
  left: -0.5rem;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 1.5rem;
  background: white;
  border-radius: 0 2px 2px 0;
}

.sidebar-nav-icon {
  width: 1.25rem;
  height: 1.25rem;
  font-size: 1rem;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* Main Content Area */
.main-content {
  margin-left: var(--sidebar-width);
  min-height: 100vh;
  width: calc(100% - var(--sidebar-width));
  display: flex;
  flex-direction: column;
}

/* Enhanced Professional Top Navigation Bar */
.navbar {
  position: sticky;
  top: 0;
  height: var(--navbar-height);
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(32px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.12);
  box-shadow: var(--shadow-lg);
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 2rem;
  transition: var(--transition-normal);
}

.navbar::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: var(--glass-gradient);
  border-radius: inherit;
  z-index: -1;
}

.navbar-left {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}

.navbar-title {
  font-size: 1.75rem;
  font-weight: 700;
  color: white;
  margin: 0;
  position: relative;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.navbar-title::after {
  content: '';
  position: absolute;
  bottom: -4px;
  left: 0;
  width: 100%;
  height: 2px;
  background: var(--primary-gradient);
  border-radius: 1px;
  transform: scaleX(0);
  transition: var(--transition-normal);
  transform-origin: left;
}

.navbar-title:hover::after {
  transform: scaleX(1);
}

.navbar-breadcrumb {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: rgba(255, 255, 255, 0.7);
  font-size: 0.875rem;
  font-weight: 500;
}

.navbar-breadcrumb i {
  opacity: 0.6;
}

.navbar-right {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.navbar-button {
  padding: 0.75rem;
  border: none;
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(12px);
  border-radius: 12px;
  color: rgba(255, 255, 255, 0.8);
  cursor: pointer;
  transition: var(--transition-normal);
  border: 1px solid rgba(255, 255, 255, 0.15);
  position: relative;
  overflow: hidden;
}

.navbar-button::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  transition: var(--transition-normal);
}

.navbar-button:hover {
  background: rgba(255, 255, 255, 0.2);
  color: white;
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
  border: 1px solid rgba(255, 255, 255, 0.3);
}

.navbar-button:hover::before {
  left: 100%;
}

.status-indicator {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  transition: var(--transition-normal);
}

.status-indicator::before {
  content: '';
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 50%;
  background-color: currentColor;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.8; transform: scale(1.1); }
}

.status-indicator.success {
  color: var(--success-500);
  border-color: rgba(16, 185, 129, 0.3);
}

.status-indicator.warning {
  color: var(--warning-500);
  border-color: rgba(245, 158, 11, 0.3);
}

.status-indicator.error {
  color: var(--error-500);
  border-color: rgba(239, 68, 68, 0.3);
}

/* Modern Button System */
.btn {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  font-size: 0.875rem;
  font-weight: 600;
  border-radius: 12px;
  border: 1px solid transparent;
  cursor: pointer;
  transition: var(--transition-normal);
  text-decoration: none;
  position: relative;
  overflow: hidden;
}

.btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  transition: var(--transition-normal);
}

.btn:hover::before {
  left: 100%;
}

.btn-primary {
  background: var(--primary-gradient);
  color: white;
  box-shadow: var(--shadow-md);
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}

.btn-outline {
  background: rgba(255, 255, 255, 0.1);
  color: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(12px);
}

.btn-outline:hover {
  background: rgba(255, 255, 255, 0.2);
  color: white;
  border-color: rgba(255, 255, 255, 0.3);
  transform: translateY(-1px);
}

.btn-error {
  background: var(--error-gradient);
  color: white;
  box-shadow: var(--shadow-md);
}

.btn-error:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}

/* Modern Dashboard Welcome Section */
.dashboard-welcome {
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(24px);
  border-radius: 24px;
  padding: 3rem;
  margin-bottom: 2rem;
  border: 1px solid rgba(255, 255, 255, 0.12);
  box-shadow: var(--shadow-xl);
  position: relative;
  overflow: hidden;
}

.dashboard-welcome::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -50%;
  width: 200px;
  height: 200px;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.1) 0%, transparent 70%);
  border-radius: 50%;
  animation: float 8s ease-in-out infinite;
}

.welcome-content {
  position: relative;
  z-index: 2;
}

.welcome-title {
  font-size: 2.5rem;
  font-weight: 700;
  color: white;
  margin-bottom: 1rem;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  background: linear-gradient(135deg, #ffffff 0%, #e2e8f0 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.welcome-subtitle {
  font-size: 1.125rem;
  color: rgba(255, 255, 255, 0.8);
  margin: 0;
  font-weight: 400;
}

.welcome-actions {
  margin-top: 2rem;
  display: flex;
  align-items: center;
  gap: 1rem;
}

.system-time {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: rgba(255, 255, 255, 0.7);
  font-size: 0.875rem;
  font-weight: 500;
}

/* Enhanced Grid Systems */
.metrics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 2rem;
  margin-bottom: 2rem;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 2rem;
  margin-bottom: 2rem;
}

.span-2 {
  grid-column: span 2;
}

.span-3 {
  grid-column: span 3;
}

/* Modern Config Cards */
.config-card {
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(24px);
  border-radius: 20px;
  padding: 2rem;
  border: 1px solid rgba(255, 255, 255, 0.12);
  box-shadow: var(--shadow-lg);
  transition: var(--transition-normal);
  position: relative;
  overflow: hidden;
}

.config-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-xl);
  background: rgba(255, 255, 255, 0.12);
}

.config-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.config-header h3 {
  color: white;
  font-size: 1.25rem;
  font-weight: 600;
  margin: 0;
}

.config-header i {
  color: rgba(255, 255, 255, 0.6);
  font-size: 1.25rem;
}

.config-content {
  color: rgba(255, 255, 255, 0.9);
}

.config-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.config-item:last-child {
  border-bottom: none;
}

.config-label {
  font-weight: 500;
  color: rgba(255, 255, 255, 0.7);
}

.config-value {
  font-weight: 600;
  color: white;
  font-family: 'JetBrains Mono', 'Fira Code', 'Monaco', monospace;
}

/* Modern Ripple Effect */
@keyframes ripple {
  to {
    transform: scale(2);
    opacity: 0;
  }
}

.ripple {
  position: absolute;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.6);
  transform: scale(0);
  animation: ripple 0.6s linear;
  pointer-events: none;
}

/* Enhanced Form Styles */
.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  color: rgba(255, 255, 255, 0.9);
  font-weight: 500;
  font-size: 0.875rem;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 0.75rem 1rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(12px);
  color: white;
  font-size: 0.875rem;
  transition: var(--transition-normal);
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
  outline: none;
  border-color: var(--primary-500);
  background: rgba(255, 255, 255, 0.15);
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

/* Modern Badge System */
.badge {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.badge-success {
  background: rgba(16, 185, 129, 0.15);
  color: var(--success-500);
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.badge-warning {
  background: rgba(245, 158, 11, 0.15);
  color: var(--warning-500);
  border: 1px solid rgba(245, 158, 11, 0.3);
}

.badge-error {
  background: rgba(239, 68, 68, 0.15);
  color: var(--error-500);
  border: 1px solid rgba(239, 68, 68, 0.3);
}

.badge-info {
  background: rgba(14, 165, 233, 0.15);
  color: #0ea5e9;
  border: 1px solid rgba(14, 165, 233, 0.3);
}

/* Enhanced User Cards */
.users-container {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 2rem;
  margin-top: 2rem;
}

.users-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.user-card {
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(24px);
  border-radius: 16px;
  padding: 1.5rem;
  border: 1px solid rgba(255, 255, 255, 0.12);
  box-shadow: var(--shadow-md);
  transition: var(--transition-normal);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.user-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
  background: rgba(255, 255, 255, 0.12);
}

.user-info {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.user-name {
  color: white;
  font-weight: 600;
  font-size: 1.125rem;
}

.user-details {
  display: flex;
  gap: 1rem;
  align-items: center;
}

.user-role {
  font-size: 0.75rem;
  color: rgba(255, 255, 255, 0.6);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.user-status {
  padding: 0.25rem 0.5rem;
  border-radius: 8px;
  font-size: 0.75rem;
  font-weight: 500;
}

.user-status.active {
  background: rgba(16, 185, 129, 0.15);
  color: var(--success-500);
}

.user-actions {
  display: flex;
  gap: 0.5rem;
}

.add-user-form {
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(24px);
  border-radius: 20px;
  padding: 2rem;
  border: 1px solid rgba(255, 255, 255, 0.12);
  box-shadow: var(--shadow-lg);
}

.add-user-form h3 {
  color: white;
  margin-bottom: 1.5rem;
  font-size: 1.25rem;
  font-weight: 600;
}
}

.status-indicator.error {
  background-color: rgba(239, 68, 68, 0.1);
  color: #dc2626;
}

/* Enhanced Professional Content Area */
.content {
  flex: 1;
  margin-left: var(--sidebar-width);
  padding: 2rem;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  min-height: calc(100vh - var(--navbar-height));
  position: relative;
  width: calc(100% - var(--sidebar-width));
}

.content::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: 
    radial-gradient(600px circle at var(--mouse-x, 50%) var(--mouse-y, 50%), rgba(255, 255, 255, 0.1), transparent 40%),
    linear-gradient(135deg, rgba(102, 126, 234, 0.8), rgba(118, 75, 162, 0.8));
  opacity: 0.9;
  z-index: -1;
}

.page-container {
  max-width: 1200px;
  margin: 0 auto;
  position: relative;
  z-index: 1;
}

.page-header {
  margin-bottom: 2rem;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 20px;
  padding: 2rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px 0 rgba(31, 38, 135, 0.37);
}

.page-title {
  font-size: 2rem;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 0.5rem 0;
  background: var(--primary-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.page-description {
  color: #64748b;
  font-size: 1rem;
  margin: 0;
}

/* Enhanced Professional Metric Cards */
.metric-card {
  background: rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(24px);
  border-radius: 24px;
  padding: 2.5rem;
  border: 1px solid rgba(255, 255, 255, 0.18);
  box-shadow: var(--shadow-xl);
  position: relative;
  overflow: hidden;
  transition: var(--transition-normal);
  cursor: pointer;
}

.metric-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.1), rgba(255, 255, 255, 0.05));
  opacity: 0;
  transition: var(--transition-normal);
  border-radius: 24px;
}

.metric-card:hover {
  transform: translateY(-8px) scale(1.02);
  box-shadow: var(--shadow-2xl);
}

.metric-card:hover::before {
  opacity: 1;
}

.metric-card.metric-primary {
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.15), rgba(99, 102, 241, 0.15));
  border: 1px solid rgba(59, 130, 246, 0.3);
}

.metric-card.metric-success {
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.15), rgba(5, 150, 105, 0.15));
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.metric-card.metric-warning {
  background: linear-gradient(135deg, rgba(245, 158, 11, 0.15), rgba(217, 119, 6, 0.15));
  border: 1px solid rgba(245, 158, 11, 0.3);
}

.metric-card.metric-error {
  background: linear-gradient(135deg, rgba(239, 68, 68, 0.15), rgba(220, 38, 38, 0.15));
  border: 1px solid rgba(239, 68, 68, 0.3);
}

.metric-card.metric-info {
  background: linear-gradient(135deg, rgba(14, 165, 233, 0.15), rgba(59, 130, 246, 0.15));
  border: 1px solid rgba(14, 165, 233, 0.3);
}

.metric-icon {
  width: 3.5rem;
  height: 3.5rem;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 1.5rem;
  font-size: 1.5rem;
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  transition: var(--transition-normal);
}

.metric-card:hover .metric-icon {
  transform: scale(1.1) rotate(5deg);
  background: rgba(255, 255, 255, 0.2);
}

.metric-content {
  position: relative;
  z-index: 2;
}

.metric-value {
  font-size: 2.5rem;
  font-weight: 700;
  line-height: 1;
  margin-bottom: 0.5rem;
  color: white;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.metric-label {
  font-size: 0.875rem;
  opacity: 0.9;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
  margin-bottom: 1rem;
}

.metric-trend {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.8);
}

.metric-change {
  font-size: 0.75rem;
  margin-top: 0.5rem;
  opacity: 0.8;
}

/* Enhanced Professional Cards */
.card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px 0 rgba(31, 38, 135, 0.37);
  overflow: hidden;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.card:hover {
  transform: translateY(-4px);
  box-shadow: 0 20px 40px -5px rgba(0, 0, 0, 0.15);
}

.card-header {
  padding: 2rem 2rem 1rem;
  border-bottom: 1px solid rgba(226, 232, 240, 0.3);
  background: rgba(248, 250, 252, 0.5);
  backdrop-filter: blur(10px);
}

.card-title {
  font-size: 1.25rem;
  font-weight: 700;
  color: #1e293b;
  margin: 0;
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.card-title i {
  color: #3b82f6;
  font-size: 1.125rem;
}

.card-subtitle {
  font-size: 0.875rem;
  color: #64748b;
  margin-top: 0.5rem;
  font-weight: 500;
}

.card-content {
  padding: 2rem;
}

.card-actions {
  padding: 1rem 2rem 2rem;
  border-top: 1px solid rgba(226, 232, 240, 0.3);
  background: rgba(248, 250, 252, 0.3);
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
}

/* Forms */
.form-group {
  margin-bottom: 1.5rem;
}

.form-label {
  display: block;
  font-weight: 500;
  color: #374151;
  margin-bottom: 0.5rem;
  font-size: 0.875rem;
}

.form-input, .form-select, .form-textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 0.875rem;
  transition: all 0.2s ease;
  background-color: white;
}

.form-input:focus, .form-select:focus, .form-textarea:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.form-checkbox {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  user-select: none;
}

.form-checkbox input[type="checkbox"] {
  width: 1rem;
  height: 1rem;
  accent-color: #3b82f6;
  cursor: pointer;
}

/* Enhanced Professional Buttons with Glass Morphism */
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 12px;
  font-size: 0.875rem;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
  backdrop-filter: blur(10px);
}

.btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.3), transparent);
  transition: left 0.5s;
}

.btn:hover::before {
  left: 100%;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: var(--primary-gradient);
  color: white;
  box-shadow: 0 4px 15px 0 rgba(59, 130, 246, 0.3);
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px 0 rgba(59, 130, 246, 0.4);
}

.btn-secondary {
  background: rgba(255, 255, 255, 0.9);
  color: #374151;
  border-color: rgba(148, 163, 184, 0.3);
  backdrop-filter: blur(15px);
}

.btn-secondary:hover {
  background: rgba(248, 250, 252, 0.95);
  border-color: #3b82f6;
  transform: translateY(-2px);
  box-shadow: 0 8px 20px 0 rgba(148, 163, 184, 0.25);
}

.btn-success {
  background: var(--success-gradient);
  color: white;
  box-shadow: 0 4px 15px 0 rgba(16, 185, 129, 0.3);
}

.btn-success:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px 0 rgba(16, 185, 129, 0.4);
}

.btn-warning {
  background: var(--warning-gradient);
  color: white;
  box-shadow: 0 4px 15px 0 rgba(245, 158, 11, 0.3);
}

.btn-warning:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px 0 rgba(245, 158, 11, 0.4);
}

.btn-danger {
  background: var(--error-gradient);
  color: white;
  box-shadow: 0 4px 15px 0 rgba(239, 68, 68, 0.3);
}

.btn-danger:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px 0 rgba(239, 68, 68, 0.4);
}

.btn-ghost {
  background: rgba(255, 255, 255, 0.7);
  color: #64748b;
  backdrop-filter: blur(10px);
}

.btn-ghost:hover {
  background: rgba(241, 245, 249, 0.9);
  color: #1e293b;
  transform: translateY(-2px);
  box-shadow: 0 8px 20px 0 rgba(148, 163, 184, 0.2);
}

.btn-sm {
  padding: 0.5rem 1rem;
  font-size: 0.8125rem;
}

.btn-lg {
  padding: 1rem 2rem;
  font-size: 1rem;
}

/* Tables */
.table-container {
  background: white;
  border: 1px solid #e2e8f0;
  border-radius: 0.75rem;
  overflow: hidden;
}

.table {
  width: 100%;
  border-collapse: collapse;
}

.table th {
  background: #f8fafc;
  padding: 1rem;
  text-align: left;
  font-weight: 600;
  font-size: 0.75rem;
  color: #64748b;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  border-bottom: 1px solid #e2e8f0;
}

.table td {
  padding: 1rem;
  border-bottom: 1px solid #f1f5f9;
  color: #1e293b;
  font-size: 0.875rem;
}

.table tr:hover {
  background: #f8fafc;
}

/* Log Viewer */
.log-viewer {
  background: #0f172a;
  color: #e2e8f0;
  padding: 1.5rem;
  border-radius: 0.5rem;
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 0.75rem;
  line-height: 1.5;
  max-height: 500px;
  overflow-y: auto;
  border: 1px solid #334155;
}

.log-entry {
  margin-bottom: 0.25rem;
  padding: 0.25rem 0;
}

.log-timestamp {
  color: #60a5fa;
  margin-right: 0.75rem;
}

.log-level {
  margin-right: 0.75rem;
  padding: 0.125rem 0.375rem;
  border-radius: 0.25rem;
  font-size: 0.625rem;
  font-weight: 600;
}

.log-level.info { background: #3b82f6; color: white; }
.log-level.warn { background: #f59e0b; color: white; }
.log-level.error { background: #ef4444; color: white; }
.log-level.debug { background: #6b7280; color: white; }

/* Notifications */
.notification-container {
  position: fixed;
  top: 1rem;
  right: 1rem;
  z-index: 1000;
  max-width: 24rem;
}

.notification {
  background: white;
  border: 1px solid #e2e8f0;
  border-radius: 0.5rem;
  padding: 1rem;
  margin-bottom: 0.5rem;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  gap: 0.75rem;
  animation: slideInRight 0.3s ease-out;
}

.notification.success {
  border-left: 4px solid #10b981;
}

.notification.error {
  border-left: 4px solid #ef4444;
}

.notification.warning {
  border-left: 4px solid #f59e0b;
}

/* Mobile Responsive */
@media (max-width: 768px) {
  .sidebar {
    transform: translateX(-100%);
  }
  
  .sidebar.open {
    transform: translateX(0);
  }
  
  .content {
    margin-left: 0;
    width: 100%;
    padding: 1rem;
  }
  
  .navbar {
    padding: 0 1rem;
  }
}

/* Dark mode support */
@media (prefers-color-scheme: dark) {
  body {
    background-color: #0f172a;
    color: #e2e8f0;
  }
  
  .navbar {
    background: #1e293b;
    border-bottom-color: #334155;
  }
  
  .navbar-title {
    color: #e2e8f0;
  }
  
  .content {
    background-color: #0f172a;
  }
  
  .card {
    background: #1e293b;
    border-color: #334155;
  }
  
  .card-header {
    background: #0f172a;
    border-bottom-color: #334155;
  }
  
  .card-title {
    color: #e2e8f0;
  }
  
  .card-actions {
    background: #0f172a;
    border-top-color: #334155;
  }
}

/* Animations */
@keyframes slideInRight {
  from {
    transform: translateX(100%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.animate-fade-in {
  animation: fadeIn 0.3s ease-out;
}

.animate-pulse {
  animation: pulse 2s infinite;
}

/* Loading States */
.loading {
  position: relative;
  pointer-events: none;
}

.loading::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 1rem;
  height: 1rem;
  margin: -0.5rem 0 0 -0.5rem;
  border: 2px solid #e2e8f0;
  border-top: 2px solid #3b82f6;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* Utility Classes */
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

/* Monitoring Page Styles */
.monitoring-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.monitoring-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 20px;
  padding: 1.5rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: var(--shadow-xl);
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
}

.monitoring-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-2xl);
}

.monitoring-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: var(--primary-gradient);
  border-radius: 20px 20px 0 0;
}

.card-header {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 1rem;
}

.card-icon {
  width: 3rem;
  height: 3rem;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.25rem;
  flex-shrink: 0;
}

.card-icon.uptime {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.card-icon.emails {
  background: linear-gradient(135deg, #84fab0 0%, #8fd3f4 100%);
  color: var(--gray-700);
}

.card-icon.success {
  background: linear-gradient(135deg, #a8edea 0%, #fed6e3 100%);
  color: var(--success-600);
}

.card-icon.connections {
  background: linear-gradient(135deg, #d299c2 0%, #fef9d7 100%);
  color: var(--primary-600);
}

.card-icon.queue {
  background: linear-gradient(135deg, #89f7fe 0%, #66a6ff 100%);
  color: var(--primary-700);
}

.card-icon.errors {
  background: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%);
  color: var(--error-600);
}

.card-title h3 {
  font-size: 1rem;
  font-weight: 600;
  color: var(--gray-900);
  margin: 0 0 0.25rem 0;
}

.card-title p {
  font-size: 0.875rem;
  color: var(--gray-500);
  margin: 0;
}

.card-metric {
  text-align: center;
  padding: 1rem 0;
}

.metric-value {
  display: block;
  font-size: 2.5rem;
  font-weight: 700;
  background: var(--primary-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  line-height: 1;
  margin-bottom: 0.5rem;
}

.metric-label {
  font-size: 0.875rem;
  color: var(--gray-500);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  font-weight: 500;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  border-radius: 12px;
  font-weight: 600;
  font-size: 0.875rem;
}

.status-indicator.healthy {
  background: var(--success-50);
  color: var(--success-600);
  border: 1px solid var(--success-200);
}

.status-indicator.warning {
  background: var(--warning-50);
  color: var(--warning-600);
  border: 1px solid var(--warning-200);
}

/* Activity Feed */
.activity-section {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 20px;
  padding: 1.5rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: var(--shadow-xl);
  margin-bottom: 2rem;
}

.section-header {
  display: flex;
  justify-content: between;
  align-items: center;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--gray-200);
}

.section-header h2 {
  font-size: 1.25rem;
  font-weight: 600;
  color: var(--gray-900);
  margin: 0;
}

.activity-feed {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.activity-item {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1rem;
  background: var(--gray-50);
  border-radius: 12px;
  border: 1px solid var(--gray-200);
  transition: all 0.2s ease;
}

.activity-item:hover {
  background: white;
  box-shadow: var(--shadow-md);
}

.activity-icon {
  width: 2.5rem;
  height: 2.5rem;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.875rem;
  flex-shrink: 0;
}

.activity-icon.success {
  background: var(--success-100);
  color: var(--success-600);
}

.activity-icon.info {
  background: var(--primary-100);
  color: var(--primary-600);
}

.activity-icon.warning {
  background: var(--warning-100);
  color: var(--warning-600);
}

.activity-content {
  flex: 1;
}

.activity-title {
  font-weight: 500;
  color: var(--gray-900);
  margin-bottom: 0.25rem;
}

.activity-time {
  font-size: 0.875rem;
  color: var(--gray-500);
}

.activity-empty {
  text-align: center;
  padding: 2rem;
  color: var(--gray-500);
  font-style: italic;
}

/* Performance Section */
.performance-section {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 20px;
  padding: 1.5rem;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: var(--shadow-xl);
}

.metric-timeframe {
  display: flex;
  gap: 0.5rem;
}

.performance-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 2rem;
  margin-top: 1.5rem;
}

.performance-chart {
  background: var(--gray-50);
  border-radius: 12px;
  padding: 1.5rem;
  border: 1px solid var(--gray-200);
}

.performance-chart h3 {
  font-size: 1rem;
  font-weight: 600;
  color: var(--gray-900);
  margin: 0 0 1rem 0;
}

.chart-placeholder {
  height: 200px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--gray-400);
  text-align: center;
}

.chart-placeholder i {
  font-size: 3rem;
  margin-bottom: 1rem;
}

.performance-metrics {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.metric-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: var(--gray-50);
  border-radius: 8px;
  border: 1px solid var(--gray-200);
}

.metric-name {
  font-weight: 500;
  color: var(--gray-700);
}

.metric-value {
  font-weight: 600;
  color: var(--primary-600);
}

/* Responsive Design for Monitoring */
@media (max-width: 768px) {
  .monitoring-grid {
    grid-template-columns: 1fr;
  }
  
  .performance-grid {
    grid-template-columns: 1fr;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 1rem;
  }
  
  .metric-timeframe {
    width: 100%;
    justify-content: flex-start;
  }
}
`

// JavaScript Code for modern SMTP Gateway GUI - Enhanced
const jsScript = `
// Modern SMTP Gateway UI - Production Ready JavaScript
class SMTPGatewayUI {
    constructor() {
        this.currentPage = window.location.pathname.split('/').pop() || 'dashboard';
        this.refreshInterval = null;
        this.notifications = [];
        this.init();
    }

    init() {
        this.updateActiveNav();
        this.loadPageData();
        this.initializeTheme();
        this.setupNotifications();
        this.bindEvents();
        this.startAutoRefresh();
        this.initializeAnimations();
        this.setupRealTimeUpdates();
    }

    // Modern Theme Management
    initializeTheme() {
        const savedTheme = localStorage.getItem('smtp-gateway-theme') || 'auto';
        this.setTheme(savedTheme);
        
        // Watch for system theme changes
        window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
            if (localStorage.getItem('smtp-gateway-theme') === 'auto') {
                this.setTheme('auto');
            }
        });
    }

    setTheme(theme) {
        const root = document.documentElement;
        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
        
        if (theme === 'auto') {
            root.classList.toggle('dark', prefersDark);
        } else {
            root.classList.toggle('dark', theme === 'dark');
        }
        
        localStorage.setItem('smtp-gateway-theme', theme);
    }

    // Enhanced Notification System
    setupNotifications() {
        // Check for notification permission
        if ('Notification' in window && Notification.permission === 'default') {
            Notification.requestPermission();
        }
    }

    showNotification(title, message, type = 'info') {
        const notification = {
            id: Date.now(),
            title,
            message,
            type,
            timestamp: new Date()
        };
        
        this.notifications.unshift(notification);
        
        // Limit notifications
        if (this.notifications.length > 5) {
            this.notifications = this.notifications.slice(0, 5);
        }
        
        // Show browser notification if permitted
        if ('Notification' in window && Notification.permission === 'granted') {
            new Notification(title, {
                body: message,
                icon: '/favicon.ico',
                tag: 'smtp-gateway'
            });
        }
        
        this.renderNotifications();
    }

    renderNotifications() {
        // This would render in-app notifications
        console.log('Notifications:', this.notifications);
    }

    // Real-time Updates
    setupRealTimeUpdates() {
        this.updateClock();
        setInterval(() => this.updateClock(), 1000);
        
        // Setup WebSocket connection if available
        if ('WebSocket' in window) {
            this.setupWebSocket();
        }
    }

    updateClock() {
        const timeElement = document.getElementById('currentTime');
        if (timeElement) {
            const now = new Date();
            timeElement.textContent = now.toLocaleTimeString();
        }
    }

    setupWebSocket() {
        // WebSocket setup for real-time updates
        try {
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            const wsUrl = protocol + '//' + window.location.host + '/ws';
            
            this.ws = new WebSocket(wsUrl);
            
            this.ws.onopen = () => {
                console.log('WebSocket connected');
                this.showNotification('Connected', 'Real-time updates enabled', 'success');
            };
            
            this.ws.onmessage = (event) => {
                const data = JSON.parse(event.data);
                this.handleRealtimeUpdate(data);
            };
            
            this.ws.onclose = () => {
                console.log('WebSocket disconnected');
                // Attempt reconnection
                setTimeout(() => this.setupWebSocket(), 5000);
            };
        } catch (error) {
            console.log('WebSocket not available');
        }
    }

    handleRealtimeUpdate(data) {
        switch (data.type) {
            case 'stats':
                this.updateDashboardStats(data.payload);
                break;
            case 'alert':
                this.showNotification('System Alert', data.message, 'warning');
                break;
            case 'error':
                this.showNotification('Error', data.message, 'error');
                break;
        }
    }

    // Enhanced Animations
    initializeAnimations() {
        // Intersection Observer for fade-in animations
        if ('IntersectionObserver' in window) {
            const observer = new IntersectionObserver((entries) => {
                entries.forEach(entry => {
                    if (entry.isIntersecting) {
                        entry.target.style.opacity = '1';
                        entry.target.style.transform = 'translateY(0)';
                    }
                });
            }, { threshold: 0.1 });

            // Observe all metric cards
            document.querySelectorAll('.metric-card, .config-card').forEach(card => {
                card.style.opacity = '0';
                card.style.transform = 'translateY(20px)';
                card.style.transition = 'opacity 0.6s ease, transform 0.6s ease';
                observer.observe(card);
            });
        }

        // Add hover effects to interactive elements
        this.enhanceInteractivity();
    }

    enhanceInteractivity() {
        // Enhanced sidebar interactions
        document.querySelectorAll('.sidebar-nav-item').forEach(item => {
            item.addEventListener('mouseenter', (e) => {
                e.target.style.transform = 'translateX(8px)';
            });
            
            item.addEventListener('mouseleave', (e) => {
                if (!e.target.classList.contains('active')) {
                    e.target.style.transform = 'translateX(0)';
                }
            });
        });

        // Enhanced button interactions
        document.querySelectorAll('.btn, .navbar-button').forEach(button => {
            button.addEventListener('click', (e) => {
                // Create ripple effect
                const ripple = document.createElement('span');
                const rect = button.getBoundingClientRect();
                const size = Math.max(rect.width, rect.height);
                const x = e.clientX - rect.left - size / 2;
                const y = e.clientY - rect.top - size / 2;
                
                ripple.style.width = ripple.style.height = size + 'px';
                ripple.style.left = x + 'px';
                ripple.style.top = y + 'px';
                ripple.classList.add('ripple');
                
                button.appendChild(ripple);
                
                setTimeout(() => {
                    ripple.remove();
                }, 600);
            });
        });
    }
    setupNotifications() {
        this.notificationContainer = this.createNotificationContainer();
    }

    createNotificationContainer() {
        const container = document.createElement('div');
        container.className = 'notification-container';
        container.style.cssText = ` + "`" + `
            position: fixed;
            top: 20px;
            right: 20px;
            z-index: 1000;
            max-width: 400px;
        ` + "`" + `;
        document.body.appendChild(container);
        return container;
    }

    showNotification(message, type = 'info', duration = 5000) {
        const notification = document.createElement('div');
        notification.className = ` + "`" + `notification notification-\${type} animate-fade-in` + "`" + `;
        notification.style.cssText = ` + "`" + `
            background: var(--background-primary);
            border: 1px solid var(--border-color);
            border-left: 4px solid var(--\${type === 'success' ? 'success' : type === 'error' ? 'error' : type === 'warning' ? 'warning' : 'primary'}-color);
            border-radius: var(--radius-md);
            padding: var(--spacing-md);
            margin-bottom: var(--spacing-sm);
            box-shadow: var(--shadow-lg);
            display: flex;
            align-items: center;
            gap: var(--spacing-sm);
            max-width: 100%;
            word-wrap: break-word;
        ` + "`" + `;

        const icon = this.getNotificationIcon(type);
        const text = document.createElement('span');
        text.textContent = message;
        text.style.flex = '1';

        const closeBtn = document.createElement('button');
        closeBtn.innerHTML = '×';
        closeBtn.style.cssText = ` + "`" + `
            background: none;
            border: none;
            font-size: 18px;
            cursor: pointer;
            color: var(--text-secondary);
            padding: 0;
            margin-left: var(--spacing-sm);
        ` + "`" + `;
        closeBtn.onclick = () => this.removeNotification(notification);

        notification.appendChild(icon);
        notification.appendChild(text);
        notification.appendChild(closeBtn);

        this.notificationContainer.appendChild(notification);

        if (duration > 0) {
            setTimeout(() => this.removeNotification(notification), duration);
        }

        return notification;
    }

    getNotificationIcon(type) {
        const icon = document.createElement('div');
        icon.style.cssText = ` + "`" + `
            width: 20px;
            height: 20px;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 12px;
            font-weight: bold;
            color: white;
            flex-shrink: 0;
        ` + "`" + `;

        switch (type) {
            case 'success':
                icon.style.backgroundColor = 'var(--success-color)';
                icon.textContent = '✓';
                break;
            case 'error':
                icon.style.backgroundColor = 'var(--error-color)';
                icon.textContent = '!';
                break;
            case 'warning':
                icon.style.backgroundColor = 'var(--warning-color)';
                icon.textContent = '⚠';
                break;
            default:
                icon.style.backgroundColor = 'var(--primary-color)';
                icon.textContent = 'i';
        }

        return icon;
    }

    removeNotification(notification) {
        notification.style.opacity = '0';
        notification.style.transform = 'translateX(100%)';
        setTimeout(() => {
            if (notification.parentNode) {
                notification.parentNode.removeChild(notification);
            }
        }, 300);
    }

    // Navigation
    updateActiveNav() {
        document.querySelectorAll('.nav-link').forEach(link => {
            const href = link.getAttribute('href');
            if (href && href.includes(this.currentPage)) {
                link.classList.add('active');
            } else {
                link.classList.remove('active');
            }
        });
    }

    // Event Binding
    bindEvents() {
        // Form submissions
        document.addEventListener('submit', (e) => {
            if (e.target.matches('form')) {
                this.handleFormSubmit(e);
            }
        });

        // Button clicks
        document.addEventListener('click', (e) => {
            if (e.target.matches('.btn') || e.target.closest('.btn')) {
                this.handleButtonClick(e);
            }
        });

        // Real-time search
        document.addEventListener('input', (e) => {
            if (e.target.matches('[data-search]')) {
                this.handleSearch(e);
            }
        });

        // Auto-save for forms
        document.addEventListener('change', (e) => {
            if (e.target.matches('[data-autosave]')) {
                this.handleAutoSave(e);
            }
        });

        // Keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            this.handleKeyboardShortcuts(e);
        });

        // Window visibility for auto-refresh
        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                this.stopAutoRefresh();
            } else {
                this.startAutoRefresh();
            }
        });
    }

    // Form Handling
    handleFormSubmit(e) {
        e.preventDefault();
        const form = e.target;
        const formData = new FormData(form);
        const action = form.getAttribute('action') || window.location.pathname;
        const method = form.getAttribute('method') || 'POST';

        this.showLoadingState(form);

        fetch(action, {
            method: method,
            body: formData
        })
        .then(response => response.json())
        .then(data => {
            this.hideLoadingState(form);
            if (data.success) {
                this.showNotification(data.message || 'Operation completed successfully', 'success');
                this.refreshPageData();
            } else {
                this.showNotification(data.error || 'Operation failed', 'error');
            }
        })
        .catch(error => {
            this.hideLoadingState(form);
            this.showNotification('Network error: ' + error.message, 'error');
        });
    }

    // Button Handling
    handleButtonClick(e) {
        const button = e.target.matches('.btn') ? e.target : e.target.closest('.btn');
        const action = button.getAttribute('data-action');
        const confirm = button.getAttribute('data-confirm');

        if (confirm && !window.confirm(confirm)) {
            e.preventDefault();
            return;
        }

        if (action) {
            e.preventDefault();
            this.performAction(action, button);
        }
    }

    // Search Handling
    handleSearch(e) {
        const searchTerm = e.target.value.toLowerCase();
        const targetSelector = e.target.getAttribute('data-search');
        const targets = document.querySelectorAll(targetSelector);

        targets.forEach(target => {
            const text = target.textContent.toLowerCase();
            const visible = text.includes(searchTerm);
            target.style.display = visible ? '' : 'none';
        });
    }

    // Auto-save
    handleAutoSave(e) {
        const field = e.target;
        const form = field.closest('form');
        
        if (form) {
            clearTimeout(this.autoSaveTimeout);
            this.autoSaveTimeout = setTimeout(() => {
                this.saveFormData(form);
            }, 1000);
        }
    }

    saveFormData(form) {
        const formData = new FormData(form);
        const action = form.getAttribute('data-autosave-endpoint') || '/api/autosave';

        fetch(action, {
            method: 'POST',
            body: formData
        })
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                this.showNotification('Settings auto-saved', 'success', 2000);
            }
        })
        .catch(() => {
            // Silently fail for auto-save
        });
    }

    // Keyboard Shortcuts
    handleKeyboardShortcuts(e) {
        if (e.ctrlKey || e.metaKey) {
            switch (e.key) {
                case 's':
                    e.preventDefault();
                    this.saveCurrentForm();
                    break;
                case 'r':
                    e.preventDefault();
                    this.refreshPageData();
                    break;
            }
        }

        if (e.key === 'Escape') {
            this.closeModals();
        }
    }

    // API Actions
    performAction(action, button) {
        this.showLoadingState(button);

        const data = this.getButtonData(button);
        
        fetch(` + "`" + `/api/\${action}` + "`" + `, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        })
        .then(response => response.json())
        .then(data => {
            this.hideLoadingState(button);
            if (data.success) {
                this.showNotification(data.message || 'Action completed successfully', 'success');
                this.refreshPageData();
            } else {
                this.showNotification(data.error || 'Action failed', 'error');
            }
        })
        .catch(error => {
            this.hideLoadingState(button);
            this.showNotification('Network error: ' + error.message, 'error');
        });
    }

    getButtonData(button) {
        const data = {};
        
        // Get data attributes
        Array.from(button.attributes).forEach(attr => {
            if (attr.name.startsWith('data-') && attr.name !== 'data-action' && attr.name !== 'data-confirm') {
                const key = attr.name.replace('data-', '').replace(/-([a-z])/g, (g) => g[1].toUpperCase());
                data[key] = attr.value;
            }
        });

        return data;
    }

    // Loading States
    showLoadingState(element) {
        element.classList.add('loading');
        element.disabled = true;
    }

    hideLoadingState(element) {
        element.classList.remove('loading');
        element.disabled = false;
    }

    // Data Loading
    loadPageData() {
        if (this.currentPage === 'dashboard') {
            this.loadDashboardData();
        } else if (this.currentPage === 'logs') {
            this.loadLogsData();
        }
    }

    refreshPageData() {
        this.loadPageData();
    }

    loadDashboardData() {
        fetch('/api/stats')
            .then(response => response.json())
            .then(data => {
                this.updateDashboardStats(data);
            })
            .catch(error => {
                console.error('Failed to load dashboard data:', error);
            });
    }

    updateDashboardStats(data) {
        // Update metric cards
        Object.entries(data.stats || {}).forEach(([key, value]) => {
            const element = document.querySelector(` + "`" + `[data-metric="\${key}"]` + "`" + `);
            if (element) {
                this.animateValue(element, parseInt(element.textContent) || 0, value);
            }
        });

        // Update status indicators
        Object.entries(data.status || {}).forEach(([key, status]) => {
            const element = document.querySelector(` + "`" + `[data-status="\${key}"]` + "`" + `);
            if (element) {
                element.className = ` + "`" + `status-indicator \${status}` + "`" + `;
                element.textContent = status;
            }
        });
    }

    animateValue(element, start, end, duration = 1000) {
        const range = end - start;
        const minTimer = 50;
        const stepTime = Math.abs(Math.floor(duration / range));
        const timer = Math.max(stepTime, minTimer);
        const startTime = new Date().getTime();
        const endTime = startTime + duration;
        
        const run = () => {
            const now = new Date().getTime();
            const remaining = Math.max((endTime - now) / duration, 0);
            const value = Math.round(end - (remaining * range));
            element.textContent = value.toLocaleString();
            
            if (value !== end) {
                setTimeout(run, timer);
            }
        };
        
        run();
    }

    loadLogsData() {
        const logLevel = document.querySelector('#logLevel')?.value || 'all';
        const logLines = document.querySelector('#logLines')?.value || '100';
        
        fetch(` + "`" + `/api/logs?level=\${logLevel}&lines=\${logLines}` + "`" + `)
            .then(response => response.json())
            .then(data => {
                this.updateLogsDisplay(data.logs || []);
            })
            .catch(error => {
                console.error('Failed to load logs:', error);
            });
    }

    updateLogsDisplay(logs) {
        const logViewer = document.querySelector('.log-viewer');
        if (!logViewer) return;

        logViewer.innerHTML = '';
        
        logs.forEach(log => {
            const logEntry = document.createElement('div');
            logEntry.className = 'log-entry animate-slide-in';
            
            logEntry.innerHTML = ` + "`" + `
                <span class="log-timestamp">\${log.timestamp}</span>
                <span class="log-level \${log.level}">\${log.level.toUpperCase()}</span>
                <span class="log-message">\${log.message}</span>
            ` + "`" + `;
            
            logViewer.appendChild(logEntry);
        });

        // Auto-scroll to bottom
        logViewer.scrollTop = logViewer.scrollHeight;
    }

    // Auto-refresh
    startAutoRefresh() {
        this.stopAutoRefresh();
        
        if (this.currentPage === 'dashboard') {
            this.autoRefreshInterval = setInterval(() => {
                this.loadDashboardData();
            }, 30000); // Refresh every 30 seconds
        } else if (this.currentPage === 'logs') {
            this.autoRefreshInterval = setInterval(() => {
                this.loadLogsData();
            }, 10000); // Refresh every 10 seconds
        }
    }

    stopAutoRefresh() {
        if (this.autoRefreshInterval) {
            clearInterval(this.autoRefreshInterval);
            this.autoRefreshInterval = null;
        }
    }

    // Utility Methods
    saveCurrentForm() {
        const form = document.querySelector('form');
        if (form) {
            const event = new Event('submit', { bubbles: true, cancelable: true });
            form.dispatchEvent(event);
        }
    }

    closeModals() {
        // Close any open modals or dropdowns
        document.querySelectorAll('.modal, .dropdown-menu').forEach(element => {
            element.style.display = 'none';
        });
    }

    // Clipboard functionality
    copyToClipboard(text) {
        if (navigator.clipboard) {
            navigator.clipboard.writeText(text).then(() => {
                this.showNotification('Copied to clipboard', 'success', 2000);
            });
        } else {
            // Fallback for older browsers
            const textArea = document.createElement('textarea');
            textArea.value = text;
            document.body.appendChild(textArea);
            textArea.select();
            document.execCommand('copy');
            document.body.removeChild(textArea);
            this.showNotification('Copied to clipboard', 'success', 2000);
        }
    }

    // Export functionality
    exportData(format = 'json') {
        const data = this.gatherPageData();
        let content, filename, mimeType;

        switch (format) {
            case 'csv':
                content = this.convertToCSV(data);
                filename = ` + "`" + `smtp-gateway-data-\${new Date().toISOString().split('T')[0]}.csv` + "`" + `;
                mimeType = 'text/csv';
                break;
            case 'json':
            default:
                content = JSON.stringify(data, null, 2);
                filename = ` + "`" + `smtp-gateway-data-\${new Date().toISOString().split('T')[0]}.json` + "`" + `;
                mimeType = 'application/json';
        }

        this.downloadFile(content, filename, mimeType);
    }

    gatherPageData() {
        // Gather current page data for export
        const data = {
            timestamp: new Date().toISOString(),
            page: this.currentPage,
            data: {}
        };

        // Add page-specific data gathering logic here
        return data;
    }

    convertToCSV(data) {
        // Simple CSV conversion
        if (Array.isArray(data)) {
            const headers = Object.keys(data[0] || {});
            const csv = [
                headers.join(','),
                ...data.map(row => headers.map(header => row[header]).join(','))
            ].join('\\n');
            return csv;
        }
        return JSON.stringify(data);
    }

    downloadFile(content, filename, mimeType) {
        const blob = new Blob([content], { type: mimeType });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
    }
}

// Global utility functions
function formatBytes(bytes) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function formatDuration(seconds) {
    const units = [
        { label: 'd', value: 86400 },
        { label: 'h', value: 3600 },
        { label: 'm', value: 60 },
        { label: 's', value: 1 }
    ];

    for (const unit of units) {
        if (seconds >= unit.value) {
            const value = Math.floor(seconds / unit.value);
            return ` + "`" + `\${value}\${unit.label}` + "`" + `;
        }
    }
    return '0s';
}

function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

function throttle(func, limit) {
    let inThrottle;
    return function() {
        const args = arguments;
        const context = this;
        if (!inThrottle) {
            func.apply(context, args);
            inThrottle = true;
            setTimeout(() => inThrottle = false, limit);
        }
    }
}

/* Enterprise Features CSS Classes */
.metric-details {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid rgba(226, 232, 240, 0.3);
}

.metric-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 1rem;
  margin-bottom: 1rem;
}

.metric-item {
  text-align: center;
}

.metric-item .metric-label {
  font-size: 0.75rem;
  color: #64748b;
  text-transform: uppercase;
  font-weight: 600;
  letter-spacing: 0.05em;
}

.metric-item .metric-value {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1e293b;
  display: block;
  margin-top: 0.25rem;
}

/* Grid Span Classes */
.span-2 {
  grid-column: span 2;
}

.span-3 {
  grid-column: span 3;
}

/* Configuration Cards */
.config-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px 0 rgba(31, 38, 135, 0.37);
  overflow: hidden;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.config-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 24px -5px rgba(0, 0, 0, 0.1);
}

.config-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1.5rem 2rem;
  border-bottom: 1px solid rgba(226, 232, 240, 0.3);
  background: rgba(248, 250, 252, 0.5);
  backdrop-filter: blur(10px);
}

.config-header h3 {
  font-size: 1.125rem;
  font-weight: 600;
  color: #1e293b;
  margin: 0;
}

.config-header i {
  color: #3b82f6;
  font-size: 1.25rem;
}

.config-content {
  padding: 2rem;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1.5rem;
}

.config-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 0;
  border-bottom: 1px solid rgba(226, 232, 240, 0.2);
}

.config-item:last-child {
  border-bottom: none;
}

.config-label {
  font-weight: 500;
  color: #64748b;
  font-size: 0.875rem;
}

.config-value {
  font-weight: 600;
  color: #1e293b;
  font-size: 0.875rem;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  background: rgba(248, 250, 252, 0.8);
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  border: 1px solid rgba(226, 232, 240, 0.3);
}

/* Badge Styles */
.badge {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.75rem;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  border-radius: 9999px;
  border: 1px solid transparent;
}

.badge-success {
  background: rgba(16, 185, 129, 0.1);
  color: #059669;
  border-color: rgba(16, 185, 129, 0.2);
}

.badge-warning {
  background: rgba(245, 158, 11, 0.1);
  color: #d97706;
  border-color: rgba(245, 158, 11, 0.2);
}

.badge-info {
  background: rgba(59, 130, 246, 0.1);
  color: #2563eb;
  border-color: rgba(59, 130, 246, 0.2);
}

.badge-error {
  background: rgba(239, 68, 68, 0.1);
  color: #dc2626;
  border-color: rgba(239, 68, 68, 0.2);
}

/* Button Styles */
.btn {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  font-size: 0.875rem;
  font-weight: 500;
  text-decoration: none;
  border-radius: 8px;
  border: 1px solid transparent;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  cursor: pointer;
}

.btn-outline {
  background: transparent;
  color: #3b82f6;
  border-color: rgba(59, 130, 246, 0.3);
}

.btn-outline:hover {
  background: rgba(59, 130, 246, 0.1);
  border-color: rgba(59, 130, 246, 0.5);
  transform: translateY(-1px);
}

// Legacy functions for compatibility
function testConnection() { window.smtpGatewayUI?.performAction('test'); }
function restartServer() { window.smtpGatewayUI?.performAction('restart'); }
function refreshStats() { window.smtpGatewayUI?.loadDashboardData(); }
function refreshLogs() { window.smtpGatewayUI?.loadLogsData(); }
function exportConfig() { window.smtpGatewayUI?.exportData('json'); }
function clearLogs() { window.smtpGatewayUI?.performAction('clear-logs'); }

// Initialize the application when DOM is ready
document.addEventListener('DOMContentLoaded', () => {
    window.smtpGatewayUI = new SMTPGatewayUI();
});
`
