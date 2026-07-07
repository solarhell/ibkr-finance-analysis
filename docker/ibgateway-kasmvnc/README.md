# IB Gateway with KasmVNC

Run IB Gateway inside a Linux container with browser access through KasmVNC.

This image follows the same basic pattern as `Gloridust/WechatOnCloud`:

- `lscr.io/linuxserver/baseimage-kasmvnc:debianbookworm`
- Openbox instead of XFCE
- `/defaults/autostart` starts the application directly
- a container init hook refreshes the Openbox autostart file on every boot
- an `xdotool` watchdog keeps the IB Gateway window visible

Build:

```bash
docker build -t ibgateway-kasmvnc docker/ibgateway-kasmvnc
```

Run:

```bash
docker run -d --name ibgateway-kasmvnc-run \
  -p 127.0.0.1:6901:3001 \
  -p 127.0.0.1:6900:3000 \
  -p 127.0.0.1:4001:4001 \
  -p 127.0.0.1:4002:4002 \
  -e PUID=1000 \
  -e PGID=1000 \
  -e TZ=Asia/Shanghai \
  -e CUSTOM_USER=kasmuser \
  -e PASSWORD=kasmvnc123 \
  -v ibgateway-jts:/config/Jts \
  ibgateway-kasmvnc
```

Open:

```text
https://127.0.0.1:6901
```

Use the browser Basic Auth prompt:

- Username: `kasmuser`
- Password: `kasmvnc123`

Do not open the page as `http://user:pass@host`; modern browsers block some
KasmVNC frontend `fetch()` calls when credentials are embedded in the URL.

KasmVNC ports from the linuxserver base image:

- `3000`: HTTP
- `3001`: HTTPS

The default VNC geometry is `1920x1080`. Override it with:

```bash
-e VNC_GEOMETRY=2560x1440
```

The browser client defaults are tuned for local high-quality use:

- Lossless treatment: `9`
- Stream preset: `Lossless`
- JPEG/WebP quality: `9`
- Maximum frame rate: `60`

IB Gateway API ports:

- Live: `4001`
- Paper: `4002`

The API ports become useful after you log in to IB Gateway and enable the API
settings inside the Gateway session.

Chinese/Japanese/Korean and emoji fonts are installed so the IB language menu
does not show missing glyph boxes.
