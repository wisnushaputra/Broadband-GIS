# UI_UX.md

# Broadband GIS Monitoring System

Version: 1.0

Design Style: Modern NOC Dashboard

Target User:

* NOC Operator
* Supervisor
* Administrator

---

# 1. Design Principles

UI harus:

* Cepat dibaca
* Minim klik
* Fokus monitoring
* Realtime
* Mobile Responsive
* Dark Mode First

Inspirasi:

* MikroTik The Dude
* Zabbix
* UISP
* Grafana
* PRTG

---

# 2. Color System

## Status Colors

ONLINE

Color:

#22C55E

Green

---

LOS

Color:

#EF4444

Red

---

DYING_GASP

Color:

#F97316

Orange

---

OFFLINE

Color:

#6B7280

Gray

---

CRITICAL ALERT

Color:

#DC2626

---

WARNING ALERT

Color:

#F59E0B

---

INFO ALERT

Color:

#3B82F6

---

# 3. Application Layout

Structure:

Top Navbar

↓

Sidebar

↓

Content Area

↓

Footer

---

# 4. Login Page

Route:

/login

Components:

* Logo
* Username
* Password
* Login Button

Layout:

Centered Card

Features:

* Remember Login
* Show Password
* Dark Mode

---

# 5. Main Layout

Sidebar Width:

280px

Topbar Height:

64px

Content:

Fluid

Sidebar Menu:

Dashboard

GIS Monitoring

Customers

OLT Monitoring

PON Monitoring

Event Logs

Alerts

Settings

---

# 6. Dashboard Page

Route:

/

Purpose:

NOC Overview

---

Section 1

Statistics Cards

Layout:

4 Columns

Cards:

Total Customers

Total OLT

Total PON

Active Alerts

---

Section 2

ONU Status Summary

Cards:

🟢 Online

🔴 LOS

🟠 Dying Gasp

⚫ Offline

---

Section 3

Recent Events

Table:

Customer

Old Status

New Status

Time

---

Section 4

Mass Outage Alerts

Cards:

Alert Level

OLT

PON

Affected ONU

---

# 7. GIS Monitoring Page

Route:

/map

Purpose:

Realtime Customer Map

Layout:

Full Screen

---

Left Sidebar

Width:

400px

Contains:

Search

Filters

Status Summary

Customer List

---

Map Area

Leaflet Fullscreen

---

Map Filters

Status

OLT

PON

Customer Name

Customer ID

---

Marker Colors

Green

ONLINE

Red

LOS

Orange

DYING_GASP

Gray

OFFLINE

---

Marker Popup

Customer Name

Customer ID

Address

OLT

PON

ONU

Serial Number

Status

Last Update

Button:

View Detail

---

Cluster Behavior

Zoom Out:

Cluster Markers

Zoom In:

Individual Markers

---

# 8. Customers Page

Route:

/customers

Purpose:

Manage Customer Data

---

Top Actions

Import CSV

Add Customer

Export Data

---

Filters

Customer ID

Customer Name

OLT

PON

Status

---

Table Columns

Customer ID

Name

Address

OLT

PON

ONU

Status

Last Update

Actions

---

Customer Detail Drawer

Fields:

Customer Information

Location

ONU Information

Realtime Status

Event History

---

# 9. OLT Monitoring Page

Route:

/olts

Purpose:

Monitor OLT Devices

---

Cards

Total OLT

Connected

Disconnected

Total ONU

---

OLT Table

Name

Vendor

IP Address

Status

Last Poll

Total ONU

Actions

---

OLT Detail Page

Tabs:

Overview

PON

Customers

Events

---

Overview Cards

Online ONU

Offline ONU

LOS

Dying Gasp

---

# 10. PON Monitoring Page

Route:

/pons

Purpose:

Monitor PON Utilization

---

Table

OLT

PON

Total ONU

Online

Offline

LOS

Dying Gasp

Actions

---

PON Detail

Cards

Total ONU

Online

Offline

LOS

Dying Gasp

---

Customer List

Table

Customer ID

Name

ONU

Status

---

# 11. Event Logs Page

Route:

/events

Purpose:

Track Status Changes

---

Filters

Date Range

Status

Customer ID

OLT

PON

---

Table Columns

Time

Customer

Old Status

New Status

Message

---

Status Badge Colors

ONLINE

Green

LOS

Red

DYING_GASP

Orange

OFFLINE

Gray

---

# 12. Alerts Page

Route:

/alerts

Purpose:

Mass Outage Monitoring

---

Alert Cards

Critical

Warning

Info

---

Table Columns

Level

OLT

PON

Affected ONU

Percentage

Status

Created At

---

Alert Detail

Information:

OLT

PON

Affected ONU

Customer List

Resolution Status

---

# 13. Settings Page

Route:

/settings

Purpose:

System Configuration

---

Tabs

General

OLT

Monitoring

Security

---

Monitoring Settings

Polling Interval

Mass Outage Threshold

Event Retention

---

# 14. Realtime Notifications

Position:

Top Right

---

Events

Customer Offline

LOS Detected

Dying Gasp Detected

Mass Outage

OLT Disconnected

---

Behavior

Auto Hide:

5 Seconds

Manual Close:

Supported

---

# 15. Charts

Library:

Recharts

---

Dashboard Charts

ONU Status Distribution

Pie Chart

---

Events Timeline

Line Chart

---

OLT Utilization

Bar Chart

---

# 16. Mobile Responsive

Breakpoints

Desktop

≥ 1280px

---

Tablet

768px - 1279px

---

Mobile

≤ 767px

---

Behavior

Sidebar Collapse

Cards Stack

Responsive Tables

---

# 17. Loading States

Use Skeleton Components

Pages:

Dashboard

Map

Customers

OLT

PON

Events

---

# 18. Empty States

Examples

No Customers

No Events

No Alerts

No OLT

Display:

Icon

Title

Description

Action Button

---

# 19. Error States

Display:

Friendly Message

Retry Button

Technical Details Hidden

---

# 20. UI Component Library

Recommended:

shadcn/ui

Components:

Button

Card

Dialog

Drawer

Badge

Table

Tabs

Toast

Input

Select

Sheet

Tooltip

Skeleton

Pagination

---

# 21. UX Rules

Always show:

Status Color

Status Text

Last Updated

---

Maximum 3 Clicks Rule

User must reach customer detail within 3 clicks.

---

Search Response Time

Target:

< 1 second

---

Realtime Update

No Page Refresh Required

Use WebSocket

---

# 22. Dark Mode

Default Theme:

Dark

Support:

Light Mode

---

Dark Theme Priority

Background:

#0F172A

Cards:

#1E293B

Text:

#F8FAFC

---

# 23. Future UI (V2)

ODP Monitoring

Fiber Route Map

ONU Optical Monitoring

Technician Dispatch

Mobile App Layout

WhatsApp Alerts Center

End of Document
