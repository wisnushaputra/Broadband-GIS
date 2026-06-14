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

* [ ] User dapat login
* [ ] JWT berhasil dibuat
* [ ] JWT berhasil divalidasi
* [ ] Route terlindungi
* [ ] Role berhasil diterapkan
* [ ] Password tersimpan bcrypt
* [ ] Logout berhasil

Done When

Semua endpoint yang membutuhkan login tidak bisa diakses tanpa token.

---

# MODULE 2

OLT Management

---

Acceptance Criteria

* [ ] Tambah OLT
* [ ] Edit OLT
* [ ] Hapus OLT
* [ ] Test Connection
* [ ] Validasi IP Address
* [ ] Validasi Credential

Done When

Admin dapat mengelola daftar OLT tanpa akses database langsung.

---

# MODULE 3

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

---

# MODULE 4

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

---

# MODULE 5

SSH Engine

---

Acceptance Criteria

* [ ] SSH connect berhasil
* [ ] SSH reconnect berhasil
* [ ] Timeout handling
* [ ] Connection pooling
* [ ] Retry mechanism

Done When

OLT dapat dipolling stabil selama 24 jam.

---

# MODULE 6

OLT Parser

---

Acceptance Criteria

* [ ] Parse ONU Index
* [ ] Parse ONU ID
* [ ] Parse PON
* [ ] Parse Working
* [ ] Parse LOS
* [ ] Parse DyingGasp
* [ ] Parse Offline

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

* [ ] Scheduler berjalan
* [ ] Worker Pool berjalan
* [ ] Polling interval configurable
* [ ] Update status realtime
* [ ] Event trigger berjalan

Done When

Status ONU berubah otomatis tanpa intervensi user.

---

# MODULE 8

Dashboard

---

Acceptance Criteria

* [ ] Total Customers
* [ ] Total OLT
* [ ] Total PON
* [ ] Online ONU
* [ ] Offline ONU
* [ ] LOS ONU
* [ ] Dying Gasp ONU
* [ ] Recent Events

Done When

Operator dapat memahami kondisi jaringan dalam < 30 detik.

---

# MODULE 9

GIS Monitoring

---

Acceptance Criteria

* [ ] Marker tampil
* [ ] Marker clustering
* [ ] Marker filtering
* [ ] Popup detail
* [ ] Search pelanggan
* [ ] Status color

Done When

Operator dapat menemukan pelanggan pada peta dalam < 10 detik.

---

# MODULE 10

Customer Search

---

Acceptance Criteria

Search By:

* [ ] Customer ID
* [ ] Nama
* [ ] ONU ID
* [ ] Serial Number
* [ ] OLT
* [ ] PON

Done When

Pelanggan ditemukan dalam < 1 detik.

---

# MODULE 11

OLT Monitoring

---

Acceptance Criteria

* [ ] List OLT
* [ ] OLT Statistics
* [ ] Last Polling
* [ ] Total ONU
* [ ] Online ONU
* [ ] Offline ONU
* [ ] LOS ONU

Done When

Operator dapat melihat kondisi OLT tanpa login ke CLI.

---

# MODULE 12

PON Monitoring

---

Acceptance Criteria

* [ ] List PON
* [ ] Statistik PON
* [ ] Detail PON
* [ ] Daftar ONU
* [ ] Daftar Pelanggan

Done When

Operator dapat mengetahui kondisi setiap PON.

---

# MODULE 13

Realtime Updates

---

Acceptance Criteria

* [ ] WebSocket connect
* [ ] Auto reconnect
* [ ] Realtime dashboard
* [ ] Realtime map
* [ ] Realtime alerts

Done When

Tidak perlu refresh halaman untuk melihat perubahan.

---

# MODULE 14

Event Logging

---

Acceptance Criteria

* [ ] Event tersimpan
* [ ] Event dapat dicari
* [ ] Event dapat difilter
* [ ] Event detail tersedia

Done When

Semua perubahan status tercatat.

---

# MODULE 15

Mass Outage Detection

---

Acceptance Criteria

* [ ] Threshold configurable
* [ ] Evaluasi setiap polling
* [ ] Alert otomatis dibuat
* [ ] Alert tampil di dashboard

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

* [ ] Alert List
* [ ] Alert Detail
* [ ] Alert Filter
* [ ] Alert Status

Done When

Supervisor dapat melihat seluruh gangguan massal.

---

# MODULE 17

Settings

---

Acceptance Criteria

* [ ] Polling Interval
* [ ] Outage Threshold
* [ ] Event Retention

Done When

Konfigurasi dapat diubah tanpa restart aplikasi.

---

# MODULE 18

Logging

---

Acceptance Criteria

* [ ] Application Logs
* [ ] Polling Logs
* [ ] SSH Logs
* [ ] Error Logs

Done When

Semua error dapat ditelusuri.

---

# MODULE 19

Deployment

---

Acceptance Criteria

* [ ] Docker Compose
* [ ] Backend Container
* [ ] Frontend Container
* [ ] Nginx Reverse Proxy
* [ ] SSL HTTPS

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

* [ ] Login berjalan
* [ ] OLT Management berjalan
* [ ] Customer Import berjalan
* [ ] SSH Polling berjalan
* [ ] ONU Status Parsing berjalan
* [ ] Dashboard berjalan
* [ ] GIS Monitoring berjalan
* [ ] Event Logging berjalan
* [ ] Mass Outage Detection berjalan
* [ ] WebSocket berjalan
* [ ] Docker Deployment berjalan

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
