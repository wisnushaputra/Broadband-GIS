#!/bin/bash
# =============================================================================
# Broadband GIS - SQLite Database Backup Script
# =============================================================================
# Usage: ./scripts/backup.sh
# Recommended: Add to crontab for daily backups
#   0 2 * * * /path/to/broadband-gis/scripts/backup.sh >> /var/log/broadband-backup.log 2>&1
# =============================================================================

set -euo pipefail

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
DB_CONTAINER="${DB_CONTAINER:-backend}"
DB_PATH_INSIDE="${DB_PATH_INSIDE:-/app/data/broadband_gis.db}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="broadband_gis_${TIMESTAMP}.db"

echo "============================================="
echo "Broadband GIS Backup - $(date)"
echo "============================================="

# Create backup directory if it doesn't exist
mkdir -p "${BACKUP_DIR}"

# Perform backup using SQLite .backup command (safe, no locking issues)
echo "[1/3] Starting database backup..."

if command -v docker &> /dev/null; then
    # Docker environment: exec into the container
    docker exec "${DB_CONTAINER}" sqlite3 "${DB_PATH_INSIDE}" ".backup '/tmp/backup.db'"
    docker cp "${DB_CONTAINER}:/tmp/backup.db" "${BACKUP_DIR}/${BACKUP_FILE}"
    docker exec "${DB_CONTAINER}" rm -f /tmp/backup.db
else
    # Direct host environment: use local sqlite3
    LOCAL_DB="${DB_PATH_INSIDE}"
    sqlite3 "${LOCAL_DB}" ".backup '${BACKUP_DIR}/${BACKUP_FILE}'"
fi

echo "[2/3] Backup created: ${BACKUP_DIR}/${BACKUP_FILE}"

# Verify backup integrity
INTEGRITY=$(sqlite3 "${BACKUP_DIR}/${BACKUP_FILE}" "PRAGMA integrity_check;" 2>/dev/null || echo "FAILED")
if [ "${INTEGRITY}" = "ok" ]; then
    echo "       Integrity check: PASSED"
else
    echo "       Integrity check: FAILED - backup may be corrupted!"
    exit 1
fi

BACKUP_SIZE=$(du -h "${BACKUP_DIR}/${BACKUP_FILE}" | cut -f1)
echo "       Backup size: ${BACKUP_SIZE}"

# Rotate old backups - keep only the last N days
echo "[3/3] Cleaning up backups older than ${RETENTION_DAYS} days..."
DELETED=$(find "${BACKUP_DIR}" -name "broadband_gis_*.db" -mtime +${RETENTION_DAYS} -print -delete | wc -l)
echo "       Deleted ${DELETED} old backup(s)"

REMAINING=$(find "${BACKUP_DIR}" -name "broadband_gis_*.db" | wc -l)
echo ""
echo "Backup complete. ${REMAINING} backup(s) stored in ${BACKUP_DIR}"
echo "============================================="
