# Despliegue

Guía para convertir el mini PC en el HTPC de TV-Stream: Ubuntu 24.04, sesión Xorg, servidor y cliente como servicios, apagado por polkit y Wake-on-LAN.

## 1. Hardware y BIOS

Antes de instalar nada, en la BIOS/UEFI:

| Ajuste | Valor | Motivo |
|---|---|---|
| Wake on LAN / Power On By PCI-E | **Enabled** | Permite despertar con magic packet. |
| ErP Ready / EuP | **Disabled** | ErP corta la alimentación del NIC en S5 y rompe el WOL. |
| Deep Sleep / S5 Wake | Disabled / Enabled según placa | Debe permitir WOL desde apagado total. |
| Restore on AC Power Loss | **Power On** | Si se va la luz, el equipo vuelve solo. |
| Secure Boot | Opcional | Solo molesta si usas drivers fuera del kernel. |

Comprueba la interfaz de red:

```sh
ip -br link
sudo ethtool enp1s0 | grep -i wake
```

Debe aparecer `Wake-on: g` (magic). Si no:

```sh
sudo ethtool -s enp1s0 wol g
```

## 2. Instalación de Ubuntu

- Ubuntu **24.04 LTS Desktop**.
- Usuario dedicado `tv` con autologin. El servidor correrá como usuario de sistema `tvstream`.
- Sin cifrado de disco (o con clave introducida manualmente; incompatible con arranque desatendido).
- Reserva DHCP en el router para la MAC del equipo. Anota IP y MAC.

## 3. Sesión Xorg

`--wid` no funciona en Wayland. Desactívalo:

```ini
# /etc/gdm3/custom.conf
[daemon]
WaylandEnable=false
AutomaticLoginEnable=true
AutomaticLogin=tv
```

Reinicia y confirma:

```sh
echo $XDG_SESSION_TYPE   # debe imprimir x11
```

Si en algún momento se usa Wayland, Electron debe lanzarse con `--ozone-platform=x11` y mpv con `WAYLAND_DISPLAY` eliminado del entorno y `--vo=gpu,x11`.

## 4. Paquetes

```sh
sudo apt update
sudo apt install -y mpv ffmpeg sqlite3 ethtool curl
```

El cliente se instala desde el `.deb` generado por `electron-builder`:

```sh
sudo dpkg -i tvstream-client_*.deb
```

## 5. Servidor como servicio

```ini
# /etc/systemd/system/tvstreamd.service
[Unit]
Description=TV-Stream server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=tvstream
Group=tvstream
ExecStart=/usr/local/bin/tvstreamd --config /etc/tvstream/config.yaml
Restart=on-failure
RestartSec=2
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=/var/lib/tvstream /media
Environment=TVSTREAM_LOG_LEVEL=info

[Install]
WantedBy=multi-user.target
```

```sh
sudo useradd --system --home /var/lib/tvstream --shell /usr/sbin/nologin tvstream
sudo install -d -o tvstream -g tvstream /var/lib/tvstream /etc/tvstream
sudo install -m 0644 tvstreamd /usr/local/bin/tvstreamd
sudo systemctl daemon-reload
sudo systemctl enable --now tvstreamd
```

## 6. Cliente a pantalla completa

Servicio de usuario con reinicio automático:

```ini
# ~/.config/systemd/user/tvstream-client.service
[Unit]
Description=TV-Stream client
After=graphical-session.target
PartOf=graphical-session.target

[Service]
Type=simple
ExecStart=/usr/bin/tvstream-client --kiosk
Restart=always
RestartSec=3

[Install]
WantedBy=graphical-session.target
```

```sh
systemctl --user daemon-reload
systemctl --user enable tvstream-client.service
```

Si `DISPLAY` no llega al servicio, alterna con un autostart clásico:

```ini
# ~/.config/autostart/tvstream-client.desktop
[Desktop Entry]
Type=Application
Name=TV-Stream
Exec=/usr/bin/tvstream-client --kiosk
X-GNOME-Autostart-enabled=true
```

## 7. Apagado sin sudo (polkit)

```js
// /etc/polkit-1/rules.d/50-tvstream.rules
polkit.addRule(function (action, subject) {
  const allowed = [
    'org.freedesktop.login1.power-off',
    'org.freedesktop.login1.power-off-multiple-sessions',
    'org.freedesktop.login1.reboot',
    'org.freedesktop.login1.reboot-multiple-sessions'
  ]
  if (allowed.indexOf(action.id) !== -1 && subject.user === 'tvstream') {
    return polkit.Result.YES
  }
})
```

```sh
sudo systemctl restart polkit
```

Verifica con un apagado real (guarda antes tu trabajo); no debe pedir contraseña:

```sh
sudo -u tvstream systemctl poweroff
```

## 8. Wake-on-LAN persistente

**NetworkManager** (por defecto en Ubuntu Desktop):

```sh
nmcli connection modify "Wired connection 1" 802-3-ethernet.wake-on-lan magic
nmcli connection up "Wired connection 1"
```

**systemd-networkd** (alternativa):

```ini
# /etc/systemd/network/10-wol.link
[Match]
OriginalName=enp1s0

[Link]
WakeOnLan=magic
```

Comprueba tras reiniciar:

```sh
sudo ethtool enp1s0 | grep -i wake   # Wake-on: g
```

## 9. Red

- **Reserva DHCP** en el router para la MAC del mini PC (la IP no debe cambiar; el QR del móvil la guarda).
- **Desactivar aislamiento de clientes** (AP isolation) en la Wi-Fi; si no, el móvil no alcanza al servidor ni el broadcast sale.
- Firewall local, solo LAN:

```sh
sudo ufw allow from 192.168.1.0/24 to any port 8080 proto tcp
sudo ufw enable
```

- Opcional: `avahi-daemon` para descubrimiento mDNS (`tvstream.local`).

## 10. Sin suspensión ni salvapantallas

```sh
sudo systemctl mask sleep.target suspend.target hibernate.target hybrid-sleep.target
```

```sh
gsettings set org.gnome.desktop.session idle-delay 0
gsettings set org.gnome.desktop.screensaver lock-enabled false
gsettings set org.gnome.settings-daemon.plugins.power sleep-inactive-ac-type 'nothing'
```

## 11. Backup

systemd no interpreta `$(...)` en `ExecStart`, así que el backup va en un script:

```sh
#!/bin/sh
# /usr/local/bin/tvstream-backup.sh
set -eu
mkdir -p /var/backups/tvstream
sqlite3 /var/lib/tvstream/tvstream.db \
  ".backup '/var/backups/tvstream/tvstream-$(date +%F).db'"
find /var/backups/tvstream -name 'tvstream-*.db' -mtime +14 -delete
```

```sh
sudo install -m 0755 tvstream-backup.sh /usr/local/bin/tvstream-backup.sh
```

```ini
# /etc/systemd/system/tvstream-backup.service
[Unit]
Description=Backup TV-Stream database

[Service]
Type=oneshot
User=tvstream
ExecStart=/usr/local/bin/tvstream-backup.sh
```

```ini
# /etc/systemd/system/tvstream-backup.timer
[Unit]
Description=Daily TV-Stream backup

[Timer]
OnCalendar=daily
Persistent=true

[Install]
WantedBy=timers.target
```

```sh
sudo install -d -o tvstream -g tvstream /var/backups/tvstream
sudo systemctl enable --now tvstream-backup.timer
```

## 12. Diagnóstico

```sh
systemctl status tvstreamd
journalctl -u tvstreamd -f
systemctl --user status tvstream-client
curl -s http://127.0.0.1:8080/health
sudo ethtool enp1s0 | grep -i wake
```

Prueba de WOL desde el móvil con el equipo **apagado** (no suspendido):

```sh
# desde otro equipo Linux de la LAN
wakeonlan -i 192.168.1.255 AA:BB:CC:DD:EE:FF
```

## 13. Actualización

1. Compilar servidor y cliente (`make build`).
2. Parar el cliente: `systemctl --user stop tvstream-client`.
3. Instalar binarios y `.deb`.
4. `sudo systemctl restart tvstreamd` (aplica migraciones).
5. Arrancar el cliente y verificar reproducción y emparejamiento.

## Checklist final

- [ ] Sesión X11 activa.
- [ ] `systemctl status tvstreamd` en verde.
- [ ] Cliente arranca solo al iniciar sesión.
- [ ] `--wid` incrusta el vídeo (sin ventana separada de mpv).
- [ ] El QR empareja con el móvil.
- [ ] El mando controla reproducción y volumen.
- [ ] `Wake-on: g` tras reiniciar.
- [ ] WOL funciona con el equipo apagado desde la misma Wi-Fi.
- [ ] Apagado desde el móvil funciona sin contraseña.
- [ ] El equipo no se suspende ni se bloquea.
- [ ] Backup diario programado.
