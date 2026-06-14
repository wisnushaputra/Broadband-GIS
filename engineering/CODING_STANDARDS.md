# CODING_STANDARDS.md

# Broadband GIS Monitoring System

Version: 1.0

Status: Engineering Standards

---

# Purpose

Dokumen ini mendefinisikan standar pengembangan yang wajib diikuti oleh seluruh developer dan AI Coding Agent.

Tujuan:

* Konsistensi kode
* Maintainability
* Scalability
* Readability
* Production Readiness

Semua implementasi harus mengikuti standar ini.

---

# General Principles

## Simplicity First

Pilih solusi paling sederhana yang memenuhi kebutuhan.

Hindari over-engineering.

---

## Readability First

Kode harus mudah dibaca manusia.

Kode dibaca lebih sering daripada ditulis.

---

## Production Ready

Jangan membuat kode demo.

Setiap kode harus siap digunakan pada lingkungan produksi.

---

## Security By Default

Seluruh fitur harus mempertimbangkan aspek keamanan.

---

# Technology Standards

## Backend

Language:

Go 1.24+

Framework:

Gin

ORM:

GORM

Database:

SQLite (MVP)

PostgreSQL (Future)

Realtime:

WebSocket

---

## Frontend

Framework:

React

Language:

TypeScript

Build Tool:

Vite

CSS:

TailwindCSS

Map:

Leaflet

Data Fetching:

React Query

State Management:

Zustand

---

# Backend Project Structure

internal/

├── api/
├── handlers/
├── services/
├── repositories/
├── models/
├── parser/
├── scheduler/
├── websocket/
├── middleware/
├── auth/
├── config/
└── utils/

---

# Layer Responsibilities

## Handler

Responsibilities:

* Receive request
* Validate request
* Call service
* Return response

Must NOT:

* Execute SQL
* Contain business logic

---

## Service

Responsibilities:

* Business logic
* Data processing
* Validation rules

Must NOT:

* Access database directly

---

## Repository

Responsibilities:

* Database access

Must NOT:

* Contain business logic

---

# Naming Conventions

## Go Files

Use:

customer_service.go

olt_repository.go

event_handler.go

Avoid:

CustomerService.go

CUSTOMER.go

---

## Go Structs

Use:

Customer

OLTDevice

EventLog

---

## Functions

Use:

GetCustomerByID()

CreateEventLog()

UpdateONUStatus()

---

## Variables

Use:

customerID

oltDevice

eventLogs

Avoid:

customer_id

olt_device

event_logs

---

# API Standards

Base URL:

/api/v1

---

All Responses:

{
"success": true,
"message": "Success",
"data": {}
}

---

Error Responses:

{
"success": false,
"message": "Validation failed",
"errors": []
}

---

# HTTP Status Codes

200

Success

201

Created

400

Bad Request

401

Unauthorized

403

Forbidden

404

Not Found

409

Conflict

422

Validation Error

500

Server Error

---

# Validation Rules

Validate all inputs.

Never trust client data.

Examples:

Customer ID required

OLT Name required

IP Address valid

Coordinates valid

---

# Database Standards

## Primary Key

Use:

id INTEGER PRIMARY KEY

---

## UUID

All business entities must have UUID.

Example:

uuid TEXT UNIQUE

---

## Timestamps

All tables must contain:

created_at

updated_at

---

## Soft Delete

Use only if required.

Avoid unnecessary soft delete.

---

# Query Standards

Always use repository layer.

Never execute SQL from:

Handlers

Services

Middleware

---

Bad:

handler → SQL

---

Good:

handler

↓

service

↓

repository

↓

database

---

# Logging Standards

Every error must be logged.

---

Log Levels

DEBUG

INFO

WARN

ERROR

---

Log Format

JSON

Example:

{
"level": "error",
"service": "polling",
"message": "ssh timeout"
}

---

# Error Handling

Never ignore errors.

Bad:

result, _ := service.Get()

---

Good:

result, err := service.Get()

if err != nil {
return err
}

---

# SSH Standards

One Connection Per OLT

Never:

One Connection Per ONU

---

Timeout:

10 Seconds

---

Retries:

3 Attempts

---

Connection Pooling Required

---

# Polling Standards

Polling Interval:

Default 60 Seconds

---

Worker Pool Required

---

Maximum Concurrent Workers:

10

---

No Blocking Operations

---

# Event Standards

Only create events when status changes.

Example:

ONLINE → LOS

Create Event

---

ONLINE → ONLINE

Do Not Create Event

---

# WebSocket Standards

Realtime only.

Do not send unnecessary updates.

---

Events:

dashboard.updated

customer.status.changed

event.created

alert.created

---

# Frontend Structure

src/

├── pages/
├── components/
├── layouts/
├── hooks/
├── services/
├── store/
├── routes/
├── types/
└── utils/

---

# React Standards

Use Functional Components Only

---

Use TypeScript Strict Mode

---

Use React Query For:

API Calls

Caching

Refetching

---

Use Zustand For:

UI State

Filters

Map State

---

# Component Naming

Good:

CustomerTable

MapView

OLTCard

EventTimeline

---

Bad:

table

card

component1

---

# UI Standards

Use:

shadcn/ui

---

Use:

Responsive Design

---

Dark Mode First

---

Show Loading State

---

Show Empty State

---

Show Error State

---

# Map Standards

Leaflet Required

---

Marker Colors

ONLINE

Green

LOS

Red

DYING_GASP

Orange

OFFLINE

Gray

---

Use Marker Clustering

---

# Security Standards

Passwords:

bcrypt

---

JWT Expiration:

24 Hours

---

Never Store:

Plain Password

---

Encrypt:

OLT Credentials

---

# Git Standards

Branch Naming

feature/customer-import

feature/olt-monitoring

bugfix/event-logging

---

Commit Format

feat:

fix:

refactor:

docs:

chore:

---

Examples

feat: add customer csv import

fix: websocket reconnect issue

docs: update api specification

---

# Performance Standards

Dashboard Load

< 3 Seconds

---

Search Response

< 1 Second

---

Polling

< 60 Seconds

---

Support

2.000 - 10.000 ONU

---

# Code Quality Rules

No Dead Code

No Unused Imports

No Hardcoded Credentials

No Duplicate Logic

No Magic Numbers

Use Constants

---

# AI Coding Rules

Before implementing any feature:

1. Read PRD.md
2. Read ARCHITECTURE.md
3. Read DATABASE.md
4. Read API_SPEC.md
5. Read UI_UX.md
6. Read TASKS.md

Follow TASKS.md sequentially.

Do not skip phases.

Do not invent features outside PRD.

Do not change database schema without updating DATABASE.md.

Do not create endpoints outside API_SPEC.md.

---

# Definition Of Done

Feature is complete only if:

* Backend implemented
* Database migration created
* API documented
* Frontend implemented
* Validation added
* Error handling added
* Logging added
* Responsive UI added
* Tested successfully

End of Document
