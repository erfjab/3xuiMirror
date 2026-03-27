# 3x-ui Offline Mirror

A single self-contained binary that serves all required x-ui installation files offline.

## Run

```bash
chmod +x ./3xuiMirror_amd64
./3xuiMirror_amd64
# custom port
./3xuiMirror_amd64 9000
```

The binary prints the install command on startup.

## Keep it running (systemd)

Create `/etc/systemd/system/mirror.service`:

```ini
[Unit]
Description=3x-ui Offline Mirror
After=network.target

[Service]
ExecStart=/opt/mirror/3xuiMirror_amd64
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Then:

```bash
systemctl daemon-reload
systemctl enable --now mirror
```

## Install x-ui from this mirror

```bash
MIRROR_BASE_URL='http://<SERVER_IP>:8080' XUI_SKIP_SSL=1 \
bash <(curl -Ls 'http://<SERVER_IP>:8080/mhsanaei/3x-ui/master/install.sh')
```
