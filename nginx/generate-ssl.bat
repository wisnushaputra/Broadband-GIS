@echo off
echo Generasi SSL Certificate Lokal untuk Broadband GIS...

mkdir ssl 2>nul
cd ssl

openssl req -x509 -nodes -days 365 -newkey rsa:2048 -keyout key.pem -out cert.pem -subj "/C=ID/ST=DKI/L=Jakarta/O=BroadbandGIS/CN=localhost"

echo Sertifikat SSL berhasil dibuat! (cert.pem dan key.pem)
cd ..
pause
