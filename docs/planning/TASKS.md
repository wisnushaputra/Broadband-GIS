# TASKS.md

# Broadband GIS Monitoring System

Version: 1.0

Status: MVP Development Roadmap

---

# Development Rules

Before starting:

* Read PRD.md
* Read ARCHITECTURE.md
* Read DATABASE.md

Follow tasks sequentially.

Do not skip dependencies.

Complete one phase before moving to next phase.

---

# PHASE 1 - Project Setup

Goal:

Create project foundation.

Tasks:

* [x] Initialize Git repository
* [x] Create backend project structure
* [x] Create frontend project structure
* [x] Configure Docker Compose
* [x] Configure environment variables
* [x] Configure SQLite database
* [x] Configure database migrations
* [x] Configure application logging
* [x] Configure API versioning

Deliverables:

* Backend running
* Frontend running
* Database connected

---

# PHASE 2 - Database Layer

Goal:

Create database schema.

Tasks:

* [x] Create users table
* [x] Create olt_devices table
* [x] Create pon_ports table
* [x] Create customers table
* [x] Create onu_realtime table
* [x] Create event_logs table
* [x] Create mass_outage_alerts table
* [x] Create import_history table
* [x] Create system_settings table

Deliverables:

* Database migrations complete
* Seed data support

---

# PHASE 3 - Authentication

Goal:

Secure application.

Tasks:

* [x] Login API
* [x] JWT authentication
* [x] Password hashing
* [x] Authentication middleware
* [x] Role based access control
* [x] User CRUD

Roles:

* Admin
* NOC
* Supervisor

Deliverables:

* Protected API routes
* User management

---

# PHASE 4 - OLT Management Module

Goal:

Manage monitored OLT devices.

Tasks:

* [x] Create OLT CRUD API
* [x] Create OLT validation
* [x] Create OLT list page
* [x] Create OLT create form
* [x] Create OLT edit form
* [x] Create OLT delete action
* [x] Create OLT connection test

Deliverables:

* OLT management working

---

# PHASE 5 - Customer Management

Goal:

Manage customer records.

Tasks:

* [x] Create customer CRUD API
* [x] Create customer list page
* [x] Create customer detail page
* [x] Create customer search
* [x] Create customer filters
* [x] Create CSV upload endpoint
* [x] Create CSV parser
* [x] Create CSV validation

Validation:

* Duplicate Customer ID
* Duplicate ONU
* Missing Required Fields
* Invalid Coordinates

Deliverables:

* Customer import working

---

# PHASE 6 - SSH Engine

Goal:

Connect to OLT devices.

Tasks:

* [x] Create SSH connection service
* [x] Create SSH connection pool
* [x] Create command executor
* [x] Create timeout handling
* [x] Create reconnect logic
* [x] Create polling worker

Deliverables:

* SSH connection stable

---

# PHASE 7 - OLT Parser

Goal:

Parse ONU status from OLT output.

Tasks:

* [x] Create ZTE parser
* [x] Parse ONU Index
* [x] Parse OMCC State
* [x] Parse Phase State
* [x] Parse ONU Status
* [x] Create status mapping

Mapping:

working → ONLINE

LOS → LOS

DyingGasp → DYING_GASP

OffLine → OFFLINE

Deliverables:

* Parsed ONU status objects

---

# PHASE 8 - Polling Engine

Goal:

Realtime monitoring.

Tasks:

* [x] Create scheduler
* [x] Create worker pool
* [x] Load active OLTs
* [x] Execute polling commands
* [x] Parse responses
* [x] Update realtime table
* [x] Generate events

Polling Interval:

60 seconds

Deliverables:

* ONU status updates automatically

---

# PHASE 9 - Event Engine

Goal:

Track status changes.

Tasks:

* [x] Compare previous status
* [x] Detect status changes
* [x] Generate event logs
* [x] Store event history

Trigger Examples:

ONLINE → LOS

LOS → ONLINE

ONLINE → OFFLINE

Deliverables:

* Event logging working

---

# PHASE 10 - Dashboard API

Goal:

Provide dashboard statistics.

Tasks:

* [x] Total Customers API
* [x] Total OLT API
* [x] Total PON API
* [x] Online ONU API
* [x] Offline ONU API
* [x] LOS ONU API
* [x] Dying Gasp ONU API

Deliverables:

* Dashboard API complete

---

# PHASE 11 - Dashboard UI

Goal:

Create NOC dashboard.

Tasks:

* [x] Statistics cards
* [x] Status summary
* [x] Recent events widget
* [x] OLT summary widget
* [x] PON summary widget

Deliverables:

* Dashboard page complete

---

# PHASE 12 - GIS Monitoring

Goal:

Display customers on map.

Tasks:

* [x] Install Leaflet
* [x] Create map page
* [x] Load customer markers
* [x] Create marker clustering
* [x] Create popup component
* [x] Create status colors

Marker Colors:

Green = ONLINE

Red = LOS

Orange = DYING_GASP

Black = OFFLINE

Deliverables:

* Realtime customer map

---

# PHASE 13 - Customer Search

Goal:

Fast customer lookup.

Tasks:

* [x] Search by Name
* [x] Search by Customer ID
* [x] Search by ONU ID
* [x] Search by Serial Number
* [x] Search by OLT
* [x] Search by PON
* [x] Search by Status

Deliverables:

* Global search working

---

# PHASE 14 - OLT Monitoring

Goal:

Monitor OLT health.

Tasks:

* [x] OLT status page
* [x] Last polling display
* [x] Total ONU display
* [x] Online ONU display
* [x] Offline ONU display

Deliverables:

* OLT monitoring page

---

# PHASE 15 - PON Monitoring

Goal:

Monitor PON performance.

Tasks:

* [x] PON list page
* [x] PON detail page
* [x] ONU counts
* [x] Status breakdown

Deliverables:

* PON monitoring page

---

# PHASE 16 - WebSocket

Goal:

Realtime frontend updates.

Tasks:

* [x] WebSocket server
* [x] Connection manager
* [x] Broadcast service
* [x] Frontend socket integration
* [x] Realtime status updates

Deliverables:

* No manual refresh needed

---

# PHASE 17 - Mass Outage Detection

Goal:

Detect large scale failures.

Tasks:

* [x] Create outage rules
* [x] Calculate outage percentage
* [x] Evaluate per PON
* [x] Generate alerts
* [x] Store alerts
* [x] Dashboard warning widget

Rule:

30%+ ONU affected

Status:

LOS

or

OFFLINE

Deliverables:

* Mass outage detection active

---

# PHASE 18 - Event Log UI

Goal:

Visualize status changes.

Tasks:

* [x] Event list page
* [x] Event filters
* [x] Event detail page
* [x] Event search

Deliverables:

* Event monitoring complete

---

# PHASE 19 - System Settings

Goal:

Manage application settings.

Tasks:

* [x] Polling interval setting
* [x] Outage threshold setting
* [x] Event retention setting

Deliverables:

* Settings page complete

---

# PHASE 20 - Testing

Goal:

Ensure stability.

Tasks:

* [x] API testing
* [x] Database testing
* [x] SSH testing
* [x] Polling testing
* [x] WebSocket testing
* [x] UI testing
* [x] Load testing

Target:

10.000 ONU

Deliverables:

* Stable MVP

---

# PHASE 21 - Deployment

Goal:

Production ready deployment.

Tasks:

* [x] Build frontend
* [x] Build backend
* [x] Docker images
* [x] Docker Compose
* [x] Nginx reverse proxy
* [x] SSL configuration
* [x] Backup strategy
* [x] Monitoring setup

Deliverables:

* Production environment ready

---

# MVP Definition of Done

System can:

* Import customer CSV
* Connect to OLT
* Poll ONU status
* Display realtime dashboard
* Display realtime GIS map
* Search customers
* Show event logs
* Detect mass outages
* Support 2.000–10.000 ONU

End of Document
