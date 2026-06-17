# ACCEPTANCE_CRITERIA.md

# Broadband GIS Monitoring System

Version: 1.0

Status: Acceptance Criteria

---

# Purpose

Dokumen ini mendefinisikan kondisi yang harus dipenuhi sebelum sebuah fitur dianggap selesai.

Sebuah task tidak boleh dianggap selesai hanya karena:

* API berhasil dibuat
* Halaman berhasil tampil
* Data berhasil disimpan

Fitur dianggap selesai apabila seluruh acceptance criteria terpenuhi.

---

# Global Acceptance Criteria

Berlaku untuk semua modul.

---

## Backend

Must:

* API endpoint tersedia
* Validation berjalan
* Error handling berjalan
* Logging tersedia
* Menggunakan service layer
* Menggunakan repository layer

Must Not:

* SQL di handler
* Business logic di repository

---

## Frontend

Must:

* Responsive
* Loading state
* Empty state
* Error state
* Mobile friendly

---

## Security

Must:

* JWT Authentication
* Authorization
* Input validation

---

## Performance

Must:

* Tidak ada query N+1
* Response < 3 detik
* Search < 1 detik

---

# MODULE 1

Authentication

---

Acceptance Criteria

* [x] User dapat login
* [x] JWT berhasil dibuat
* [x] JWT berhasil divalidasi
* [x] Route terlindungi
* [x] Role berhasil diterapkan
* [x] Password tersimpan bcrypt
* [x] Logout berhasil

Done When

Semua endpoint yang membutuhkan login tidak bisa diakses tanpa token.

---

# MODULE 2

OLT Management

---

Acceptance Criteria

* [x] Tambah OLT
* [x] Edit OLT
* [x] Hapus OLT
* [x] Test Connection
* [x] Validasi IP Address
* [x] Validasi Credential

Done When

Admin dapat mengelola daftar OLT tanpa akses database langsung.

---

<!-- # MODULE 3

Customer Management

---

Acceptance Criteria

* [ ] Tambah pelanggan
* [ ] Edit pelanggan
* [ ] Hapus pelanggan
* [ ] Cari pelanggan
* [ ] Filter pelanggan
* [ ] Detail pelanggan

Done When

Data pelanggan dapat dikelola melalui UI sepenuhnya.

--- -->

<!-- # MODULE 4

CSV Import

---

Acceptance Criteria

* [ ] Upload CSV
* [ ] Validasi format
* [ ] Validasi duplicate customer_id
* [ ] Validasi duplicate ONU
* [ ] Validasi latitude
* [ ] Validasi longitude
* [ ] Menampilkan jumlah sukses
* [ ] Menampilkan jumlah gagal

Done When

1000+ pelanggan dapat diimport sekali proses tanpa error.

--- -->

# MODULE 5

SSH Engine

---

Acceptance Criteria

* [x] SSH connect berhasil
* [x] SSH reconnect berhasil
* [x] Timeout handling
* [x] Connection pooling
* [x] Retry mechanism

Done When

OLT dapat dipolling stabil selama 24 jam.

---

# MODULE 6

OLT Parser

---

Acceptance Criteria

* [x] Parse ONU Index
* [x] Parse ONU ID
* [x] Parse PON
* [x] Parse Working
* [x] Parse LOS
* [x] Parse DyingGasp
* [x] Parse Offline

Done When

Output OLT berhasil diubah menjadi JSON terstruktur.

Example:

{
"pon":"1/1/1",
"onu_id":"13",
"status":"LOS"
}

---

# MODULE 7

Polling Engine

---

Acceptance Criteria

* [x] Scheduler berjalan
* [x] Worker Pool berjalan
* [x] Polling interval configurable
* [x] Update status realtime
* [x] Event trigger berjalan

Done When

Status ONU berubah otomatis tanpa intervensi user.

---

# MODULE 8

Dashboard

---

Acceptance Criteria

* [x] Total Customers
* [x] Total OLT
* [x] Total PON
* [x] Online ONU
* [x] Offline ONU
* [x] LOS ONU
* [x] Dying Gasp ONU
* [x] Recent Events

Done When

Operator dapat memahami kondisi jaringan dalam < 30 detik.

---

# MODULE 9

GIS Monitoring

---

Acceptance Criteria

* [x] Marker tampil
* [x] Marker clustering
* [x] Marker filtering
* [x] Popup detail
* [x] Search pelanggan
* [x] Status color

Done When

Operator dapat menemukan pelanggan pada peta dalam < 10 detik.

---

# MODULE 10

Customer Search

---

Acceptance Criteria

Search By:

* [x] Customer ID
* [x] Nama
* [x] ONU ID
* [x] Serial Number
* [x] OLT
* [x] PON

Done When

Pelanggan ditemukan dalam < 1 detik.

---

# MODULE 11

OLT Monitoring

---

Acceptance Criteria

* [x] List OLT
* [x] OLT Statistics
* [x] Last Polling
* [x] Total ONU
* [x] Online ONU
* [x] Offline ONU
* [x] LOS ONU

Done When

Operator dapat melihat kondisi OLT tanpa login ke CLI.

---

# MODULE 12

PON Monitoring

---

Acceptance Criteria

* [x] List PON
* [x] Statistik PON
* [x] Detail PON
* [x] Daftar ONU
* [x] Daftar Pelanggan

Done When

Operator dapat mengetahui kondisi setiap PON.

---

# MODULE 13

Realtime Updates

---

Acceptance Criteria

* [x] WebSocket connect
* [x] Auto reconnect
* [x] Realtime dashboard
* [x] Realtime map
* [x] Realtime alerts

Done When

Tidak perlu refresh halaman untuk melihat perubahan.

---

# MODULE 14

Event Logging

---

Acceptance Criteria

* [x] Event tersimpan
* [x] Event dapat dicari
* [x] Event dapat difilter
* [x] Event detail tersedia

Done When

Semua perubahan status tercatat.

---

# MODULE 15

Mass Outage Detection

---

Acceptance Criteria

* [x] Threshold configurable
* [x] Evaluasi setiap polling
* [x] Alert otomatis dibuat
* [x] Alert tampil di dashboard

Rule

30%+

LOS

atau

OFFLINE

Dalam satu PON

Done When

Gangguan massal muncul otomatis tanpa input operator.

---

# MODULE 16

Alerts

---

Acceptance Criteria

* [x] Alert List
* [x] Alert Detail
* [x] Alert Filter
* [x] Alert Status

Done When

Supervisor dapat melihat seluruh gangguan massal.

---

# MODULE 17

Settings

---

Acceptance Criteria

* [x] Polling Interval
* [x] Outage Threshold
* [x] Event Retention

Done When

Konfigurasi dapat diubah tanpa restart aplikasi.

---

# MODULE 18

Logging

---

Acceptance Criteria

* [x] Application Logs
* [x] Polling Logs
* [x] SSH Logs
* [x] Error Logs

Done When

Semua error dapat ditelusuri.

---

# MODULE 19

Deployment

---

Acceptance Criteria

* [x] Docker Compose
* [x] Backend Container
* [x] Frontend Container
* [x] Nginx Reverse Proxy
* [x] SSL HTTPS

Done When

Aplikasi dapat diakses melalui domain publik.

---

# MODULE 20

Performance Testing

---

Acceptance Criteria

* [ ] 2.000 ONU
* [ ] 5.000 ONU
* [ ] 10.000 ONU

Target

Dashboard < 3s

Search < 1s

Polling < 60s

Done When

Sistem tetap stabil pada target kapasitas.

---

# MVP Release Criteria

MVP dianggap selesai jika:

* [x] Login berjalan
* [x] OLT Management berjalan
* [x] Customer Import berjalan
* [x] SSH Polling berjalan
* [x] ONU Status Parsing berjalan
* [x] Dashboard berjalan
* [x] GIS Monitoring berjalan
* [x] Event Logging berjalan
* [x] Mass Outage Detection berjalan
* [x] WebSocket berjalan
* [x] Docker Deployment berjalan

---

# Release Approval

Persyaratan sebelum produksi:


* [ ] Semua Acceptance Criteria terpenuhi
* [ ] Tidak ada bug kritikal
* [ ] Tidak ada hardcoded credential
* [ ] Backup database tersedia
* [ ] HTTPS aktif
* [ ] Dokumentasi lengkap

End of Document
