# ARCHITECTURE.md

# Broadband GIS Monitoring System

Version: 1.0

---

# 1. System Architecture Overview

Broadband GIS Monitoring System menggunakan arsitektur modular berbasis service yang terdiri dari:

* Web Frontend
* REST API Backend
* SSH Polling Engine
* Realtime WebSocket Service
* SQLite Database
* OLT Devices

---

# 2. High Level Architecture

+----------------------+
| React Frontend |
+----------+-----------+
|
REST API
|
WebSocket
|
+----------v-----------+
| Golang Backend |
+----------+-----------+
|
+------------+------------+
| |
| |
+------v------+ +-------v-------+
| SSH Engine | | Event Engine |
+------+-----+ +-------+-------+
| |
| |
+------v-----+ +-------v-------+
| OLT ZTE | | Database |
+------------+ +---------------+

---

# 3. Technology Stack

Backend:

* Golang 1.24+
* Gin Framework
* GORM
* Gorilla WebSocket
* golang.org/x/crypto/ssh

Frontend:

* React
* TypeScript
* Vite
* TailwindCSS
* Leaflet
* React Query

Database:

* SQLite (MVP)
* PostgreSQL (Future)

Infrastructure:

* Ubuntu 24.04
* Docker
* Docker Compose
* Nginx

---

# 4. Backend Architecture

Backend menggunakan pendekatan Layered Architecture.

Structure:

internal/

├── api/
├── handlers/
├── services/
├── repositories/
├── models/
├── scheduler/
├── parser/
├── websocket/
├── auth/
├── config/
└── utils/

---

# 5. Backend Layers

## API Layer

Responsibility:

* Routing
* Middleware
* Authentication
* Validation

Example:

GET /api/dashboard

GET /api/customers

GET /api/map

GET /api/events

---

## Service Layer

Business Logic.

Examples:

DashboardService

CustomerService

OLTService

MonitoringService

EventService

---

## Repository Layer

Database abstraction.

Responsibilities:

* Query database
* CRUD operations

No SQL query allowed outside repository layer.

---

# 6. Polling Engine Architecture

Polling Engine adalah core sistem.

Responsibilities:

* Connect SSH
* Execute commands
* Parse output
* Update status
* Generate events

Polling Cycle:

Scheduler

↓

Load Active OLT

↓

Connect SSH

↓

Execute Commands

↓

Parse Output

↓

Update Database

↓

Trigger Events

↓

Broadcast WebSocket

---

# 7. SSH Architecture

One Connection Per OLT

Avoid:

One Connection Per ONU

Reason:

Target:

2.000–10.000 ONU

Efficient Strategy:

1 OLT

↓

Multiple PON Commands

Example:

show gpon onu state gpon-olt_1/1/1

show gpon onu state gpon-olt_1/1/2

show gpon onu state gpon-olt_1/1/3

---

# 8. Parser Architecture

Input:

OLT Raw Output

Example:

1/1/1:13 enable disable OffLine

Output:

{
"pon":"1/1/1",
"onu_id":"13",
"status":"OFFLINE"
}

Status Mapping:

working → ONLINE

LOS → LOS

DyingGasp → DYING_GASP

OffLine → OFFLINE

---

# 9. Scheduler Architecture

Polling Interval:

60 Seconds

Flow:

Ticker

↓

OLT Queue

↓

Worker Pool

↓

SSH Polling

Recommended Workers:

5-10

Simultaneous OLT Connections

---

# 10. Event Engine

Responsibilities:

Detect status changes.

Example:

ONLINE → LOS

LOS → ONLINE

ONLINE → DYING_GASP

Generate:

Event Log

Alarm

Realtime Notification

---

# 11. WebSocket Architecture

Purpose:

Realtime Dashboard Updates

Channels:

dashboard

customers

events

map

Flow:

Status Updated

↓

Publish Event

↓

Broadcast WebSocket

↓

Frontend Updates

---

# 12. Frontend Architecture

src/

├── pages/
├── components/
├── services/
├── hooks/
├── store/
├── types/
├── layouts/
├── routes/
└── utils/

---

# 13. Frontend Modules

## Dashboard Module

Overview Statistics

Cards

Charts

Realtime Counters

---

## GIS Module

Leaflet Map

Customer Markers

Status Colors

Popup Details

---

## Customer Module

Customer List

Import CSV

Search

Filters

---

## OLT Module

OLT List

OLT Status

Connection Monitoring

---

## PON Module

PON Statistics

ONU Statistics

Mass Outage Detection

---

## Event Module

Event History

Event Timeline

Status Changes

---

# 14. State Management

React Query

Responsibilities:

Server Data

Caching

Refetching

Realtime Updates

Local State:

Zustand

Responsibilities:

Filters

UI State

Map State

---

# 15. GIS Architecture

Map Library:

Leaflet

Layers:

Customer Layer

Status Layer

Cluster Layer

Popup Layer

Marker Colors:

Green

ONLINE

Red

LOS

Orange

DYING_GASP

Black

OFFLINE

---

# 16. Realtime Status Storage

Table:

onu_realtime

Contains:

Latest Status Only

Avoid:

Saving Every Poll Result

Reason:

10.000 ONU

1 Minute Polling

14+ Million Records Per Day

Use:

Current State Table

Plus

Event Log Table

---

# 17. Event Storage Strategy

Store Only Changes.

Example:

ONLINE → LOS

LOS → ONLINE

Do Not Store:

ONLINE → ONLINE

ONLINE → ONLINE

ONLINE → ONLINE

---

# 18. Mass Outage Detection

Trigger:

More Than 30%

ONU Offline

Within Same PON

or

More Than 30%

ONU LOS

Within Same PON

Alarm Levels:

INFO

WARNING

CRITICAL

---

# 19. Security Architecture

Authentication:

JWT

Authorization:

Role Based Access Control

Roles:

Admin

NOC

Supervisor

Password:

bcrypt

---

# 20. Logging

Application Logs

SSH Logs

Polling Logs

Error Logs

Audit Logs

Rotation:

Daily

Retention:

30 Days

---

# 21. Deployment Architecture

Docker Compose

Services:

frontend

backend

database

nginx

Architecture:

Internet

↓

Nginx

↓

Frontend

↓

Backend API

↓

SQLite Database

↓

OLT SSH Connections

---

# 22. Scalability Plan

MVP:

SQLite

Single VPS

Up To 10.000 ONU

Future:

PostgreSQL

Redis

Queue System

Multi Worker Polling

Horizontal Scaling

---

# 23. Future Architecture

Version 2:

* RX Power Monitoring
* TX Power Monitoring
* ONU Temperature
* Telegram Alerts
* WhatsApp Alerts
* Billing Integration
* ODP Monitoring
* Technician Navigation
* Mobile Application

End of Document
