# PRD.md

# Broadband GIS Monitoring System

Version: 1.0

Status: MVP

Author: Product Team

---

# 1. Product Overview

Broadband GIS Monitoring System adalah aplikasi web untuk memonitor pelanggan broadband GPON secara realtime menggunakan peta interaktif (GIS) yang terintegrasi langsung dengan OLT melalui SSH.

Aplikasi digunakan oleh tim NOC untuk memantau status ONU pelanggan, lokasi pelanggan, kondisi PON, dan mendeteksi gangguan massal secara cepat.

Sistem tidak bergantung pada billing ISP dan menggunakan import data pelanggan melalui file CSV/Excel.

---

# 2. Problem Statement

Saat ini monitoring pelanggan broadband dilakukan melalui beberapa sistem berbeda:

* Billing pelanggan
* OLT CLI
* Spreadsheet pelanggan
* Google Maps

Akibatnya:

* Sulit mengetahui pelanggan yang sedang offline
* Sulit mengetahui lokasi pelanggan bermasalah
* Sulit mendeteksi gangguan massal
* Proses troubleshooting memakan waktu lama

Dibutuhkan satu dashboard terintegrasi yang dapat menampilkan status jaringan dan pelanggan secara realtime.

---

# 3. Goals

## Business Goals

* Mempercepat identifikasi gangguan pelanggan
* Mempermudah monitoring jaringan GPON
* Mengurangi waktu troubleshooting
* Menjadi dashboard utama NOC

## Technical Goals

* Mendukung 2.000–10.000 ONU
* Realtime monitoring
* Multi OLT
* Multi PON
* Ringan dijalankan pada VPS

---

# 4. Target Users

## NOC Operator

Melihat kondisi jaringan realtime.

## Supervisor

Melihat statistik jaringan dan performa operasional.

## Administrator

Mengelola data pelanggan dan konfigurasi OLT.

---

# 5. Supported OLT

Priority Vendor:

* ZTE C320
* ZTE C300

Future Support:

* Huawei

---

# 6. Data Sources

## Customer Data

Import CSV atau Excel.

Format:

customer_id
name
address
latitude
longitude
olt_name
pon_port
onu_id
onu_sn

## Realtime ONU Data

Diambil langsung dari OLT menggunakan SSH.

Contoh command:

show gpon onu state gpon-olt_1/1/1

---

# 7. Status Mapping

OLT Output:

working

System Status:

ONLINE

---

OLT Output:

LOS

System Status:

LOS

---

OLT Output:

DyingGasp

System Status:

DYING_GASP

---

OLT Output:

OffLine

System Status:

OFFLINE

---

# 8. User Stories

## Dashboard

Sebagai NOC Operator

Saya ingin melihat jumlah ONU online dan offline

Agar saya dapat mengetahui kondisi jaringan secara cepat.

---

## GIS Monitoring

Sebagai NOC Operator

Saya ingin melihat lokasi pelanggan di peta

Agar saya dapat mengetahui area gangguan.

---

## Customer Search

Sebagai NOC Operator

Saya ingin mencari pelanggan berdasarkan:

* Nama
* Customer ID
* ONU ID
* Serial Number
* OLT
* PON

Agar saya dapat menemukan pelanggan dengan cepat.

---

## Event Monitoring

Sebagai NOC Operator

Saya ingin melihat perubahan status ONU

Agar saya dapat mengetahui histori gangguan.

---

# 9. Functional Requirements

## FR-001 Dashboard Overview

Menampilkan:

* Total Customers
* Total OLT
* Total PON
* Online ONU
* Offline ONU
* LOS ONU
* Dying Gasp ONU

---

## FR-002 GIS Map Monitoring

Menampilkan seluruh pelanggan pada peta.

Marker Colors:

Green = Online

Red = LOS

Orange = Dying Gasp

Black = Offline

---

## FR-003 Customer Popup

Klik marker menampilkan:

Customer ID

Customer Name

Address

OLT

PON

ONU ID

ONU Serial Number

Current Status

Last Update

---

## FR-004 Customer Management

Import CSV

Validasi:

* Duplicate Customer ID
* Duplicate ONU
* Invalid Coordinates
* Missing Required Fields

---

## FR-005 OLT Management

CRUD OLT

Fields:

Name

IP Address

Vendor

Username

Password

Port

Status

---

## FR-006 OLT Monitoring

Menampilkan:

* OLT Status
* Last Polling
* Total ONU
* Online ONU
* Offline ONU

---

## FR-007 PON Monitoring

Menampilkan statistik per PON.

Fields:

OLT

PON

Total ONU

Online

Offline

LOS

Dying Gasp

---

## FR-008 Search & Filter

Search:

Customer Name

Customer ID

ONU ID

ONU Serial Number

OLT

PON

Status

---

## FR-009 Event Logs

Mencatat perubahan status.

Example:

ONLINE → LOS

LOS → ONLINE

ONLINE → DYING_GASP

---

## FR-010 Mass Outage Detection

Jika lebih dari 30% ONU dalam satu PON berubah menjadi:

* LOS
* Offline

Dalam periode singkat

Maka sistem membuat alarm.

---

# 10. Non Functional Requirements

## Performance

* Polling OLT maksimal 60 detik
* Dashboard load < 3 detik
* Search < 1 detik

## Scalability

* 2.000 sampai 10.000 ONU

## Security

* Authentication
* Role Based Access
* Password Encryption

## Availability

* 24/7 Operation

---

# 11. Polling Workflow

Scheduler

↓

Connect SSH

↓

Execute Command

↓

Parse Output

↓

Update Realtime Status

↓

Create Event If Status Changed

↓

Push Update via WebSocket

↓

Update Dashboard

---

# 12. Mass Outage Logic

Trigger alarm jika:

Offline ONU > 30%

atau

LOS ONU > 30%

Dalam satu PON

Status Alarm:

WARNING

CRITICAL

---

# 13. Dashboard Modules

## Dashboard

Overview Statistik

## GIS Monitoring

Realtime Map

## Customers

Customer Management

## OLT

OLT Monitoring

## PON

PON Monitoring

## Events

Event Logs

## Settings

System Configuration

---

# 14. Technology Stack

## Backend

Golang

Gin Framework

GORM

SSH Client

WebSocket

## Frontend

React

TypeScript

TailwindCSS

Leaflet

React Query

## Database

SQLite (MVP)

PostgreSQL (Future)

## Deployment

Ubuntu Server

Docker

Docker Compose

Nginx

---

# 15. MVP Scope

Included:

* Dashboard
* GIS Monitoring
* Customer Management
* OLT Management
* OLT Polling
* PON Monitoring
* Event Logs
* Search
* Mass Outage Detection

Excluded:

* Billing Integration
* RX Power Monitoring
* TX Power Monitoring
* ONU Temperature
* Mobile Application
* Telegram Notification
* WhatsApp Notification
* Ticketing
* Auto Geocoding
* Technician Navigation

---

# 16. Success Metrics

* Status ONU tampil realtime
* Lokasi pelanggan tampil pada peta
* Pencarian pelanggan < 1 detik
* Deteksi gangguan massal otomatis
* Mendukung minimal 2.000 ONU
* Sistem stabil berjalan 24 jam
