# API_SPEC.md

# Broadband GIS Monitoring System

Version: 1.0

API Style: REST API

Authentication: JWT Bearer Token

Base URL:

/api/v1

Content-Type:

application/json

---

# 1. Authentication

## Login

POST /auth/login

Request:

{
"username": "admin",
"password": "password"
}

Response:

{
"success": true,
"token": "jwt_token",
"user": {
"id": 1,
"name": "Administrator",
"role": "admin"
}
}

---

## Get Current User

GET /auth/me

Headers:

Authorization: Bearer TOKEN

Response:

{
"id": 1,
"name": "Administrator",
"role": "admin"
}

---

## Logout

POST /auth/logout

Response:

{
"success": true
}

---

# 2. Dashboard

## Dashboard Summary

GET /dashboard/summary

Response:

{
"total_customers": 5432,
"total_olts": 8,
"total_pons": 96,
"online": 5210,
"offline": 108,
"los": 83,
"dying_gasp": 31
}

---

## Dashboard Recent Events

GET /dashboard/events

Response:

[
{
"customer_id": "110152216843",
"customer_name": "Fatmawati",
"old_status": "ONLINE",
"new_status": "LOS",
"created_at": "2026-06-01T10:00:00Z"
}
]

---

# 3. Customer Management

## List Customers

GET /customers

Query Parameters:

page

limit

search

status

olt_id

pon_id

Response:

{
"data": [],
"total": 1000,
"page": 1,
"limit": 20
}

---

## Customer Detail

GET /customers/{id}

Response:

{
"id": 1,
"customer_id": "110152216843",
"name": "Fatmawati",
"address": "Limbangan",
"latitude": -6.874639,
"longitude": 109.059651,
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"onu_id": "13",
"onu_sn": "ZTEGCB39F492"
}

---

## Create Customer

POST /customers

---

## Update Customer

PUT /customers/{id}

---

## Delete Customer

DELETE /customers/{id}

---

## Import CSV

POST /customers/import

Content-Type:

multipart/form-data

File:

customers.csv

Response:

{
"success": true,
"total_rows": 1200,
"success_rows": 1195,
"failed_rows": 5
}

---

# 4. GIS Monitoring

## Customer Map Data

GET /map/customers

Query Parameters:

status

olt_id

pon_id

Response:

[
{
"customer_id": "110152216843",
"name": "Fatmawati",
"latitude": -6.874639,
"longitude": 109.059651,
"status": "ONLINE",
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"onu_id": "13"
}
]

---

## Single Marker Detail

GET /map/customer/{customer_id}

Response:

{
"customer_id": "110152216843",
"name": "Fatmawati",
"address": "Limbangan",
"status": "ONLINE",
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"onu_id": "13",
"last_update": "2026-06-01T10:00:00Z"
}

---

# 5. OLT Management

## List OLT

GET /olts

Response:

[
{
"id": 1,
"name": "OLT-ANTAPANI-01",
"vendor": "ZTE_C320",
"ip_address": "192.168.1.1",
"status": "CONNECTED"
}
]

---

## Create OLT

POST /olts

Request:

{
"name": "OLT-ANTAPANI-01",
"vendor": "ZTE_C320",
"ip_address": "192.168.1.1",
"username": "admin",
"password": "secret"
}

---

## Update OLT

PUT /olts/{id}

---

## Delete OLT

DELETE /olts/{id}

---

## Test Connection

POST /olts/{id}/test

Response:

{
"success": true,
"status": "CONNECTED"
}

---

# 6. OLT Monitoring

## OLT Statistics

GET /olts/{id}/stats

Response:

{
"total_onu": 1024,
"online": 986,
"offline": 20,
"los": 12,
"dying_gasp": 6
}

---

## OLT PON List

GET /olts/{id}/pons

Response:

[
{
"pon": "1/1/1",
"total_onu": 80,
"online": 66,
"offline": 10,
"los": 2,
"dying_gasp": 2
}
]

---

# 7. PON Monitoring

## List PON

GET /pons

Response:

[
{
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"total_onu": 80,
"online": 66,
"offline": 10,
"los": 2,
"dying_gasp": 2
}
]

---

## PON Detail

GET /pons/{id}

Response:

{
"pon": "1/1/1",
"total_onu": 80,
"online": 66,
"offline": 10,
"los": 2,
"dying_gasp": 2
}

---

## PON Customer List

GET /pons/{id}/customers

Response:

[
{
"customer_id": "110152216843",
"name": "Fatmawati",
"status": "ONLINE"
}
]

---

# 8. Event Logs

## List Events

GET /events

Query Parameters:

page

limit

status

customer_id

date_from

date_to

Response:

{
"data": [],
"total": 100
}

---

## Event Detail

GET /events/{id}

Response:

{
"customer_name": "Fatmawati",
"old_status": "ONLINE",
"new_status": "LOS",
"message": "ONU status changed",
"created_at": "2026-06-01T10:00:00Z"
}

---

# 9. Mass Outage

## Active Alerts

GET /alerts

Response:

[
{
"alert_level": "CRITICAL",
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"affected_count": 42,
"affected_percentage": 52,
"status": "OPEN"
}
]

---

## Alert Detail

GET /alerts/{id}

Response:

{
"alert_level": "CRITICAL",
"olt": "OLT-ANTAPANI-01",
"pon": "1/1/1",
"affected_count": 42,
"affected_percentage": 52,
"message": "Mass outage detected"
}

---

# 10. System Settings

## Get Settings

GET /settings

Response:

{
"polling_interval": 60,
"mass_outage_threshold": 30
}

---

## Update Settings

PUT /settings

Request:

{
"polling_interval": 60,
"mass_outage_threshold": 30
}

---

# 11. WebSocket

Endpoint:

/ws

Authentication:

JWT Token

Purpose:

Realtime Dashboard Updates

Realtime Events:

dashboard.updated

customer.status.changed

event.created

alert.created

olt.status.changed

pon.updated

---

# 12. Standard Success Response

{
"success": true,
"message": "Operation successful",
"data": {}
}

---

# 13. Standard Error Response

{
"success": false,
"message": "Validation failed",
"errors": [
{
"field": "customer_id",
"message": "Customer ID already exists"
}
]
}

---

# 14. HTTP Status Codes

200 OK

201 Created

400 Bad Request

401 Unauthorized

403 Forbidden

404 Not Found

409 Conflict

422 Validation Error

500 Internal Server Error

End of Document
