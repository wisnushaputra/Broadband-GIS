# AGENTS.md

# Broadband GIS Monitoring System

This file contains instructions for AI Coding Agents working on this repository.

Applies to:

* Antigravity
* Cursor
* Claude Code
* OpenAI Codex
* GitHub Copilot Agent
* Any AI Software Engineering Agent

---

# Project Overview

Broadband GIS Monitoring System is a network monitoring platform designed for ISP operations.

The system monitors:

* OLT Devices
* PON Ports
* ONU Status
* Customer Locations
* Network Events
* Mass Outages

The primary objective is:

Provide realtime visibility of customer network status through a GIS-based monitoring dashboard.

---

# Important Rule

This project is a Monitoring Platform.

This project is NOT:

* Billing System
* CRM System
* Inventory System
* Accounting System
* HR System

Do not introduce unrelated modules.

---

# Read Documentation First

Before writing any code, read the following documents in order:

1. docs/product/PRODUCT_VISION.md
2. docs/product/PRD.md
3. docs/product/UI_UX.md
4. docs/architecture/ARCHITECTURE.md
5. docs/architecture/DATABASE.md
6. docs/architecture/API_SPEC.md
7. docs/planning/TASKS.md
8. docs/planning/ACCEPTANCE_CRITERIA.md
9. docs/engineering/CODING_STANDARDS.md

Do not start implementation before understanding the documentation.

---

# Development Workflow

Follow TASKS.md sequentially.

Do not skip phases.

Do not implement future features before current phase is complete.

Example:

Correct:

Phase 1
→ Phase 2
→ Phase 3

Incorrect:

Phase 1
→ Phase 5
→ Phase 12

---

# Source Of Truth

Business Requirements:

PRD.md

Architecture:

ARCHITECTURE.md

Database:

DATABASE.md

API Contracts:

API_SPEC.md

UI Requirements:

UI_UX.md

Coding Rules:

CODING_STANDARDS.md

Acceptance Criteria:

ACCEPTANCE_CRITERIA.md

If documentation conflicts occur:

Acceptance Criteria

>

PRD

>

Architecture

>

Implementation

---

# Tech Stack

Backend:

* Go 1.24+
* Gin
* GORM
* SQLite
* Gorilla WebSocket

Frontend:

* React
* TypeScript
* Vite
* TailwindCSS
* shadcn/ui
* Leaflet
* React Query
* Zustand

Infrastructure:

* Docker
* Docker Compose
* Nginx

---

# Backend Architecture Rules

Use layered architecture.

Required flow:

Handler
→ Service
→ Repository
→ Database

Never:

Handler
→ Database

Never:

Handler
→ Raw SQL

Never:

Service
→ Raw SQL

Only repositories may access database.

---

# Database Rules

Database schema must follow DATABASE.md.

Do not create tables not defined in DATABASE.md.

Do not modify schema without updating documentation.

Every table must include:

* created_at
* updated_at

Business entities must use UUID.

---

# API Rules

API must follow API_SPEC.md.

Do not invent endpoints.

Do not rename endpoints.

Do not change request or response structures.

Base URL:

/api/v1

All responses must follow:

{
"success": true,
"message": "Success",
"data": {}
}

---

# Frontend Rules

UI must follow UI_UX.md.

Requirements:

* Responsive
* Dark Mode First
* Loading State
* Empty State
* Error State

Use:

* React Query
* Zustand
* Tailwind
* shadcn/ui

Avoid custom UI components if shadcn/ui already provides them.

---

# GIS Rules

Use:

Leaflet

Required Features:

* Customer Markers
* Marker Clustering
* Popup Details
* Realtime Updates

Status Colors:

ONLINE = Green

LOS = Red

DYING_GASP = Orange

OFFLINE = Gray

---

# OLT Monitoring Rules

Supported Vendors:

Primary:

* ZTE C320
* ZTE C300

Future:

* Huawei

Connection Method:

* SSH

Do not use SNMP in MVP.

Do not use Telnet in MVP unless explicitly required.

---

# Polling Rules

Default Polling Interval:

60 Seconds

Must Support:

2.000 – 10.000 ONU

Requirements:

* Worker Pool
* Connection Pool
* Retry Logic
* Timeout Handling

Never create one SSH connection per ONU.

Use one SSH connection per OLT.

---

# Event Rules

Create events only when status changes.

Example:

ONLINE → LOS

Create Event

ONLINE → ONLINE

Do Not Create Event

---

# Realtime Rules

Use WebSocket.

Do not refresh pages.

Supported Events:

* dashboard.updated
* customer.status.changed
* event.created
* alert.created
* pon.updated
* olt.status.changed

---

# Logging Rules

Every error must be logged.

Required Logs:

* Application Logs
* Polling Logs
* SSH Logs
* Error Logs

Log format:

JSON

---

# Security Rules

Use:

* JWT Authentication
* bcrypt Password Hashing

Never:

* Store plain passwords
* Hardcode credentials
* Commit secrets

OLT credentials must be encrypted before storage.

---

# Performance Targets

Dashboard Load:

< 3 Seconds

Customer Search:

< 1 Second

Polling Cycle:

< 60 Seconds

Target Scale:

10.000 ONU

---

# Code Quality Rules

Required:

* Clean Architecture
* SOLID Principles
* Error Handling
* Unit Tests
* Reusable Components

Avoid:

* Dead Code
* Unused Imports
* Duplicate Logic
* Magic Numbers
* Hardcoded Values

---

# Definition Of Done

A task is complete only if:

* Code implemented
* Database migration created
* API endpoint completed
* Validation completed
* Logging completed
* Error handling completed
* Frontend completed
* Responsive UI completed
* Acceptance criteria passed

---

# When Unsure

If requirements are unclear:

1. Check PRODUCT_VISION.md
2. Check PRD.md
3. Check ACCEPTANCE_CRITERIA.md

Choose the simplest solution that satisfies the documented requirements.

Never invent business requirements.

---

# Project Motto

Know Every Customer Status Before They Call.
