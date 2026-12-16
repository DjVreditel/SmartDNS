export MSYS_NO_PATHCONV=1
T=${1:?folder with oem/ and shared/}
docker run --rm --privileged --pid=host alpine nsenter -t 1 -m -- sh -c 'modprobe kvm_amd || modprobe kvm_intel'
docker rm -f sdns-win >/dev/null 2>&1
docker run -d --privileged --name sdns-win -e VERSION=11l -e RAM_SIZE=6G -e CPU_CORES=6 -e DISK_SIZE=48G -e USERNAME=tester -e PASSWORD=tester \
  -p 127.0.0.1:8006:8006 -p 127.0.0.1:2223:22 -v sdns-win:/storage -v "$T/oem:/oem" -v "$T/shared:/shared" --stop-timeout 120 \
  --entrypoint /bin/bash dockurr/windows -c '[ -e /dev/kvm ] || mknod /dev/kvm c 10 232; exec /usr/bin/tini -s /run/entry.sh'
