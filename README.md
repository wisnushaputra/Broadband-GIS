# Broadband GIS Monitoring System

Broadband GIS Monitoring System is a comprehensive, realtime network monitoring platform designed specifically for Internet Service Provider (ISP) operations. It provides network administrators with real-time visibility into customer network statuses through an interactive GIS-based monitoring dashboard.

**Project Motto:** *Know Every Customer Status Before They Call.*

---

## 🎯 Primary Objective

Provide realtime visibility of customer network status through a GIS-based monitoring dashboard, allowing proactive response to network events and outages.

## 📡 Key Features

* **OLT Monitoring:** Integrates with Optical Line Terminals (ZTE C320/C300) to fetch network states via SSH polling.
* **PON Port Status:** Tracks and monitors individual GPON/EPON port performance.
* **Real-time ONU Status:** Automatically syncs and updates Optical Network Unit (ONU) statuses (ONLINE, OFFLINE, LOS, DYING GASP) without manual page reloads via WebSockets.
* **GIS Customer Mapping:** Maps customer locations using Leaflet, complete with status-based color-coding and marker clustering.
* **Auto-Discovery:** Automatically detects new ONUs in the network, provisions them into the database, and pulls down the actual customer `Name` and `Serial Number (SN)` directly from the OLT device.
* **Event Tracking & Alerting:** Tracks state changes (e.g., ONLINE → LOS) and generates logs and alerts.

---

## 🛠 Tech Stack

### **Backend**
* **Language:** Go 1.24+
* **Framework:** Gin Web Framework
* **ORM:** GORM
* **Database:** SQLite (Containerized)
* **Realtime:** Gorilla WebSocket

### **Frontend**
* **Library:** React (with TypeScript)
* **Build Tool:** Vite
* **Styling:** TailwindCSS
* **Components:** shadcn/ui
* **Mapping:** Leaflet
* **State Management:** React Query & Zustand

### **Infrastructure**
* **Containerization:** Docker & Docker Compose
* **Web Server:** Nginx (Reverse Proxy & SPA routing)

---

## 🚀 Getting Started

### Prerequisites
* **Docker** and **Docker Compose** must be installed on your system.

### Installation

1. **Clone the repository:**
   ```bash
   git clone <your-repository-url>
   cd broadband-gis-monitoring
   ```

2. **Run the application:**
   Using Docker Compose, build and start both the frontend and backend services:
   ```bash
   docker-compose up -d --build
   ```

3. **Access the application:**
   * **Frontend:** Open your browser and navigate to `http://localhost:3000`
   * **Backend API:** Available at `http://localhost:8080/api/v1`

---

## 📂 Project Structure

* `/backend` - Go-based REST API and Polling Workers.
* `/frontend` - React/Vite-based Single Page Application.
* `/nginx` - Nginx configuration for routing and WebSocket proxying.
* `/data` - Persistent storage for SQLite database (created automatically).
* `/docs` - Project documentation, API specs, PRD, architecture details, and UI/UX guidelines.

---

## ⚙️ Architecture Highlights

* **Clean Layered Architecture (Backend):** Follows `Handler → Service → Repository → Database` flow ensuring separation of concerns.
* **Concurrent Polling System:** Uses an intelligent worker pool with an SSH connection pool to poll up to 10,000 ONUs efficiently. One SSH connection is reused per OLT to prevent connection flooding.
* **Auto-Sync Engine:** The polling loop natively parses `show gpon onu detail-info` outputs across various ZTE formats (`SN`, `Sn`, `Serial number`) to populate empty customer profiles automatically.

## 📄 Documentation
For detailed information, please refer to the documents inside the `/docs` directory:
1. `docs/product/PRODUCT_VISION.md`
2. `docs/product/PRD.md`
3. `docs/product/UI_UX.md`
4. `docs/architecture/ARCHITECTURE.md`
5. `docs/architecture/DATABASE.md`
6. `docs/architecture/API_SPEC.md`
