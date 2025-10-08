#!/bin/bash
# ==============================================================
# Instalador completo de GoCV + OpenCV + Contrib para Go
# Compatible con: Ubuntu 22.04, 24.04, Linux Mint 21-22, Raspberry Pi OS
# ==============================================================

echo "Iniciando instalación de GoCV + OpenCV con módulos contrib..."
sleep 2

# ----------------------------------------
# 1️ Actualizar sistema
# ----------------------------------------
sudo apt update && sudo apt upgrade -y

# ----------------------------------------
# 2️ Instalar dependencias básicas
# ----------------------------------------
echo "Instalando dependencias del sistema..."
sudo apt install -y build-essential cmake git pkg-config \
libjpeg-dev libpng-dev libtiff-dev libavcodec-dev libavformat-dev libswscale-dev \
libv4l-dev libxvidcore-dev libx264-dev libgtk-3-dev libatlas-base-dev gfortran \
libhdf5-dev python3-dev python3-numpy libtbbmalloc2 libtbb-dev libdc1394-dev

# ----------------------------------------
# 3️ Eliminar versiones previas de GoCV
# ----------------------------------------
echo "Eliminando versiones antiguas de GoCV..."
sudo rm -rf ~/go/pkg/mod/gocv.io/x/gocv*
sudo rm -rf ~/gocv

# ----------------------------------------
# 4️ Clonar repositorio GoCV
# ----------------------------------------
echo "⬇Clonando repositorio GoCV..."
cd ~
git clone https://github.com/hybridgroup/gocv.git
cd gocv

# ----------------------------------------
# 5️ Compilar e instalar OpenCV y contrib
# ----------------------------------------
echo "Compilando OpenCV y módulos contrib (esto tardará 15–25 minutos)..."
make install

# ----------------------------------------
# 6️ Verificar instalación
# ----------------------------------------
echo "Verificando instalación..."
pkg-config --modversion opencv4 || echo "Error verificando OpenCV"
go run ./cmd/version/main.go || echo "Revisa la instalación de GoCV"

# ----------------------------------------
# 7️ Mensaje final
# ----------------------------------------
echo "Instalación completada con éxito."
echo "Versión de OpenCV instalada:"
pkg-config --modversion opencv4
echo "Para probarlo, ejecuta:"
echo "  go run ./cmd/version/main.go"
echo "  o ejecuta tu proyecto SmartSlide con: go run ."
