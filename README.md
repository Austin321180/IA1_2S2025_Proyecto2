# IA1_2S2025_Proyecto2
# comandos 

```
sudo apt update

sudo apt install -y build-essential cmake git pkg-config \
libjpeg-dev libpng-dev libtiff-dev libavcodec-dev libavformat-dev libswscale-dev \
libv4l-dev libxvidcore-dev libx264-dev libgtk-3-dev libatlas-base-dev gfortran \
libhdf5-dev python3-dev python3-numpy libtbbmalloc2 libtbb-dev libdc1394-dev

sudo rm -rf ~/go/pkg/mod/gocv.io/x/gocv*

cd libreria/

git clone https://github.com/hybridgroup/gocv.git

cd gocv

make install

pkg-config --modversion opencv4

go run ./cmd/version/main.go

```

# Ejecutar "instalar_gocv.sh" 

```
chmod +x ~/ruta/instalar_gocv.sh

bash ~/ruta/instalar_gocv.sh

```
