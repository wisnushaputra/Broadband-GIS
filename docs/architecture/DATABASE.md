# DATABASE.md

# Broadband GIS Monitoring System

Version: 1.0

Database Engine: SQLite (MVP)

Future: PostgreSQL

---

# 1. Database Design Principles

Database dirancang untuk:

* Monitoring realtime ONU
* GIS customer mapping
* Multi OLT
* Multi PON
* Event logging
* Mass outage detection

Database bukan billing system.

Data pelanggan hanya digunakan untuk kebutuhan monitoring.

---

# 2. Entity Relationship Overview

users
|
customers
|
olt_devices
|
pon_ports
|
onu_realtime
|
event_logs

Additional Tables:

system_settings

mass_outage_alerts

import_history

---

# 3. ERD

OLT
|
PON
|
CUSTOMER
|
ONU_REALTIME
|
EVENT_LOGS

---

# 4. Table: users

Purpose:

Authentication & Authorization

Columns:

id

uuid

name

email

username

password_hash

role

is_active

created_at

updated_at

Indexes:

username

email

Role Values:

admin

noc

supervisor

---

# 5. Table: olt_devices

Purpose:

Store OLT configuration

Columns:

id

uuid

name

vendor

ip_address

port

username

password_encrypted

description

is_active

last_connected_at

created_at

updated_at

Example:

OLT-ANTAPANI-01

192.168.10.10

ZTE_C320

Indexes:

name

ip_address

---

# 6. Table: pon_ports

Purpose:

Store PON information

Columns:

id

uuid

olt_id

pon_name

description

created_at

updated_at

Example:

1/1/1

1/1/2

1/1/3

Indexes:

olt_id

pon_name

Unique:

olt_id + pon_name

---

# 7. Table: customers

Purpose:

Store customer data imported from CSV

Columns:

id

uuid

customer_id

name

address

latitude

longitude

olt_id

pon_id

onu_id

onu_serial_number

notes

created_at

updated_at

Required Fields:

customer_id

name

olt_id

pon_id

onu_id

Indexes:

customer_id

name

onu_serial_number

Unique:

customer_id

olt_id + pon_id + onu_id

Example:

110152216843

Fatmawati

1/1/1

13

ZTEGCB39F492

---

# 8. Table: onu_realtime

Purpose:

Store latest ONU status only

Critical Table

Columns:

id

customer_id

status

last_seen_at

updated_at

Status Values:

ONLINE

OFFLINE

LOS

DYING_GASP

Indexes:

customer_id

status

updated_at

Important:

This table only stores current status.

No history stored here.

One Customer = One Status Record

---

# 9. Table: event_logs

Purpose:

Store ONU status changes

Columns:

id

customer_id

old_status

new_status

event_type

message

created_at

Example:

ONLINE

LOS

ONU status changed

Indexes:

customer_id

created_at

new_status

Retention:

90 Days

---

# 10. Table: mass_outage_alerts

Purpose:

Store mass outage events

Columns:

id

olt_id

pon_id

alert_level

affected_count

affected_percentage

status

message

created_at

resolved_at

Alert Levels:

INFO

WARNING

CRITICAL

Status:

OPEN

RESOLVED

Example:

PON 1/1/1

42 ONU Offline

52%

CRITICAL

Indexes:

olt_id

pon_id

status

created_at

---

# 11. Table: import_history

Purpose:

Track CSV imports

Columns:

id

filename

total_rows

success_rows

failed_rows

imported_by

created_at

Example:

customers_june.csv

1200

1195

5

Indexes:

created_at

---

# 12. Table: system_settings

Purpose:

Application configuration

Columns:

id

setting_key

setting_value

updated_at

Examples:

polling_interval

60

mass_outage_threshold

30

event_retention_days

90

Indexes:

setting_key

Unique:

setting_key

---

# 13. Customer CSV Format

Required Columns:

customer_id

name

address

latitude

longitude

olt_name

pon_port

onu_id

onu_serial_number

Example:

110152216843,
Fatmawati,
Limbangan,
-6.874639,
109.059651,
OLT-ANTAPANI-01,
1/1/1,
13,
ZTEGCB39F492

---

# 14. Status Workflow

OLT Output

↓

Parser

↓

ONU Status

↓

onu_realtime

↓

Event Detection

↓

event_logs

↓

WebSocket Broadcast

---

# 15. Status Mapping

working

↓

ONLINE

LOS

↓

LOS

DyingGasp

↓

DYING_GASP

OffLine

↓

OFFLINE

---

# 16. Event Generation Rules

Create Event If:

Status Changed

Examples:

ONLINE → LOS

ONLINE → OFFLINE

LOS → ONLINE

DYING_GASP → ONLINE

Do Not Create Event If:

ONLINE → ONLINE

LOS → LOS

OFFLINE → OFFLINE

---

# 17. Mass Outage Detection Rules

Evaluate Every Polling Cycle

Condition:

Affected ONU > 30%

Within Same PON

Status:

LOS

or

OFFLINE

Actions:

Create Alert

Broadcast WebSocket

Display Dashboard Warning

Store Alert Record

---

# 18. Recommended Indexes

customers

customer_id

name

onu_serial_number

olt_id

pon_id

status

---

onu_realtime

status

customer_id

updated_at

---

event_logs

customer_id

created_at

new_status

---

mass_outage_alerts

olt_id

pon_id

status

created_at

---

# 19. Data Retention Policy

onu_realtime

Keep Latest Record Only

event_logs

90 Days

mass_outage_alerts

180 Days

import_history

365 Days

application_logs

30 Days

---

# 20. Future Tables (V2)

odp

odp_ports

fiber_routes

onu_optical_info

telegram_notifications

whatsapp_notifications

billing_sync

technician_tasks

customer_tickets

---

# 21. Migration Strategy

MVP

SQLite

↓

5.000+ ONU

↓

PostgreSQL

No Schema Changes Required

Only Database Driver Replacement

End of Document
