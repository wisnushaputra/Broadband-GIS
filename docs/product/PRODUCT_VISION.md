# PRODUCT_VISION.md

# Broadband GIS Monitoring System

Version: 1.0

Status: Product Vision

---

# Product Vision

Menjadi platform monitoring jaringan broadband ISP yang sederhana, cepat, realtime, dan terintegrasi, sehingga tim operasional dapat mengetahui kondisi pelanggan dan jaringan dalam satu dashboard tanpa perlu membuka banyak sistem.

---

# Vision Statement

"Menyediakan visibilitas penuh terhadap jaringan broadband ISP mulai dari OLT, PON, ONU, hingga lokasi pelanggan secara realtime dalam satu platform."

---

# Why This Product Exists

Saat ini proses monitoring jaringan ISP umumnya tersebar di berbagai sistem:

* OLT CLI
* Billing System
* Spreadsheet Pelanggan
* Google Maps
* Grup WhatsApp Operasional

Akibatnya:

* Sulit mengetahui pelanggan yang sedang mengalami gangguan
* Sulit mengetahui lokasi pelanggan bermasalah
* Sulit mendeteksi gangguan massal
* Troubleshooting membutuhkan waktu lebih lama
* Informasi jaringan tidak terpusat

Broadband GIS Monitoring System dibuat untuk mengatasi masalah tersebut dengan menggabungkan data pelanggan, lokasi pelanggan, dan status ONU dalam satu dashboard realtime.

---

# Core Mission

Memberikan informasi kondisi jaringan secara realtime dan mudah dipahami oleh operator NOC.

---

# Product Principles

## Monitoring First

Fokus utama produk adalah monitoring.

Bukan billing.

Bukan CRM.

Bukan ticketing.

Semua fitur yang dikembangkan harus mendukung kebutuhan monitoring jaringan.

---

## Realtime First

Setiap perubahan status ONU harus terlihat secepat mungkin.

Target:

Kurang dari 60 detik sejak perubahan terjadi di OLT.

---

## GIS First

Lokasi pelanggan adalah komponen utama.

Setiap pelanggan harus dapat ditampilkan pada peta.

Operator harus dapat melihat area gangguan secara visual.

---

## Simplicity First

Antarmuka harus sederhana.

Operator NOC harus dapat memahami kondisi jaringan hanya dalam beberapa detik setelah login.

---

## Operational Efficiency

Produk harus membantu:

* Mengurangi waktu identifikasi gangguan
* Mengurangi waktu troubleshooting
* Meningkatkan efisiensi NOC

---

# Target Users

## Primary Users

NOC Operator

Kebutuhan:

* Monitoring realtime
* Melihat pelanggan offline
* Melihat pelanggan LOS
* Melihat pelanggan Dying Gasp
* Melihat gangguan massal

---

## Secondary Users

Supervisor

Kebutuhan:

* Statistik jaringan
* Monitoring performa operasional
* Monitoring kondisi OLT

---

## Future Users

Teknisi Lapangan

Kebutuhan:

* Lokasi pelanggan
* Informasi ONU
* Informasi OLT
* Riwayat gangguan

---

# Product Scope

## MVP

Monitoring pelanggan berbasis GIS.

Fitur utama:

* Dashboard
* GIS Monitoring
* Customer Management
* OLT Monitoring
* PON Monitoring
* Event Logs
* Mass Outage Detection

---

## Version 2

Monitoring jaringan lebih detail.

Fitur tambahan:

* RX Power Monitoring
* TX Power Monitoring
* Distance Monitoring
* ONU Temperature
* ODP Monitoring

---

## Version 3

Operasional jaringan terintegrasi.

Fitur tambahan:

* Ticketing
* Teknisi Lapangan
* WhatsApp Notification
* Telegram Notification
* Mobile Application

---

# Key Problems To Solve

## Problem 1

Operator tidak mengetahui pelanggan yang mengalami gangguan secara realtime.

Solution:

Realtime ONU Monitoring.

---

## Problem 2

Operator sulit mengetahui lokasi pelanggan yang bermasalah.

Solution:

GIS Customer Mapping.

---

## Problem 3

Gangguan massal terlambat diketahui.

Solution:

Mass Outage Detection.

---

## Problem 4

Data pelanggan dan data jaringan tidak terhubung.

Solution:

Customer-to-ONU Mapping.

---

# Success Definition

Produk dianggap berhasil jika:

* Operator dapat mengetahui pelanggan offline dalam kurang dari 1 menit.
* Operator dapat menemukan lokasi pelanggan dalam kurang dari 10 detik.
* Gangguan massal dapat terdeteksi otomatis.
* Monitoring OLT dan ONU dilakukan dalam satu dashboard.
* Sistem stabil berjalan 24 jam tanpa intervensi.

---

# Success Metrics

## Operational Metrics

Customer Search Time

Target:

< 1 Detik

---

Dashboard Load Time

Target:

< 3 Detik

---

Polling Interval

Target:

60 Detik

---

Mass Outage Detection

Target:

< 1 Menit

---

# Technical Goals

MVP Target:

* 2.000 ONU
* 10.000 ONU
* Multi OLT
* Multi PON

---

Availability Target

99.5%

---

# Long-Term Vision

Broadband GIS Monitoring System berkembang menjadi Network Operations Platform yang mampu memonitor seluruh infrastruktur ISP dalam satu sistem.

Tahapan evolusi:

Phase 1

Customer Monitoring

↓

Phase 2

ONU Monitoring

↓

Phase 3

ODP Monitoring

↓

Phase 4

Fiber Route Monitoring

↓

Phase 5

Full Network Operations Platform

---

# Non Goals

Fitur berikut bukan prioritas MVP:

* Billing System
* CRM
* Finance
* Inventory Management
* Accounting
* HR Management

Produk harus tetap fokus pada monitoring jaringan.

---

# Product Motto

"Know Every Customer Status Before They Call."

End of Document
