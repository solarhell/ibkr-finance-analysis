FROM lscr.io/linuxserver/baseimage-kasmvnc:debianbookworm@sha256:c6129530811450448ab760064b27e111fb3351fc3222af652f605a48eb518ed7

ARG TARGETARCH
ARG IBGATEWAY_CHANNEL=latest

ENV DEBIAN_FRONTEND=noninteractive \
    LANG=zh_CN.UTF-8 \
    LC_ALL=zh_CN.UTF-8 \
    LIBGL_ALWAYS_SOFTWARE=1

RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends \
      ca-certificates curl locales procps netcat-openbsd xdotool xclip wmctrl \
      fonts-wqy-zenhei fonts-wqy-microhei fonts-noto-cjk fonts-noto-color-emoji \
      libxtst6 libxrender1 libxi6 libxext6 libx11-6 libfreetype6 libfontconfig1 \
      libgtk-3-0 libnss3 libasound2 libxss1 libgbm1 libxdamage1 \
      libxkbcommon-x11-0 libxcb-icccm4 libxcb-image0 libxcb-keysyms1 \
      libxcb-render-util0 libxcb-xkb1 libxcb-cursor0 \
      libatk1.0-0 libatk-bridge2.0-0 libatspi2.0-0 libcups2 \
      libxcomposite1 libxrandr2 libxfixes3 libxshmfence1 libdrm2; \
    sed -i 's/# zh_CN.UTF-8 UTF-8/zh_CN.UTF-8 UTF-8/' /etc/locale.gen; \
    locale-gen; \
    rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    perl -0pi -e 's/-geometry 1024x768/-geometry \${VNC_GEOMETRY:-1920x1080}/g' \
      /etc/s6-overlay/s6-rc.d/svc-kasmvnc/run; \
    perl -0pi -e "s/UI\\.initSetting\\('treat_lossless', 7\\)/UI.initSetting('treat_lossless', 9)/g; s/UI\\.initSetting\\('jpeg_video_quality', 5\\)/UI.initSetting('jpeg_video_quality', 9)/g; s/UI\\.initSetting\\('webp_video_quality', 5\\)/UI.initSetting('webp_video_quality', 9)/g; s/UI\\.initSetting\\('video_quality', 2\\)/UI.initSetting('video_quality', 5)/g; s/UI\\.initSetting\\('video_area', 65\\)/UI.initSetting('video_area', 100)/g; s/UI\\.initSetting\\('video_time', 5\\)/UI.initSetting('video_time', 100)/g; s/UI\\.initSetting\\('video_scaling', 2\\)/UI.initSetting('video_scaling', 0)/g; s/UI\\.initSetting\\('framerate', 30\\)/UI.initSetting('framerate', 60)/g; s/UI\\.initSetting\\('max_video_resolution_x', 960\\)/UI.initSetting('max_video_resolution_x', 1920)/g; s/UI\\.initSetting\\('max_video_resolution_y', 540\\)/UI.initSetting('max_video_resolution_y', 1080)/g; s/UI\\.updateSetting\\('treat_lossless', 7\\)/UI.updateSetting('treat_lossless', 9)/g; s/UI\\.updateSetting\\('jpeg_video_quality', 5\\)/UI.updateSetting('jpeg_video_quality', 9)/g; s/UI\\.updateSetting\\('webp_video_quality', 5\\)/UI.updateSetting('webp_video_quality', 9)/g; s/UI\\.updateSetting\\('video_quality', 2\\)/UI.updateSetting('video_quality', 5)/g; s/UI\\.updateSetting\\('video_area', 65\\)/UI.updateSetting('video_area', 100)/g; s/UI\\.updateSetting\\('video_time', 5\\)/UI.updateSetting('video_time', 100)/g; s/UI\\.updateSetting\\('video_scaling', 2\\)/UI.updateSetting('video_scaling', 0)/g; s/UI\\.updateSetting\\('framerate', 30\\)/UI.updateSetting('framerate', 60)/g; s/UI\\.updateSetting\\('max_video_resolution_x', 960\\)/UI.updateSetting('max_video_resolution_x', 1920)/g; s/UI\\.updateSetting\\('max_video_resolution_y', 540\\)/UI.updateSetting('max_video_resolution_y', 1080)/g" \
      /usr/local/share/kasmvnc/www/app/ui.js \
      /usr/local/share/kasmvnc/www/dist/main.bundle.js

RUN set -eux; \
    case "${TARGETARCH:-arm64}" in \
      arm64) ib_arch="linux-arm" ;; \
      amd64) ib_arch="linux-x64" ;; \
      *) echo "Unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl -fsSL "https://download2.interactivebrokers.com/installers/ibgateway/${IBGATEWAY_CHANNEL}-standalone/ibgateway-${IBGATEWAY_CHANNEL}-standalone-${ib_arch}.sh" -o /tmp/ibgateway.sh; \
    chmod +x /tmp/ibgateway.sh; \
    /tmp/ibgateway.sh -q -dir /opt/ibgateway; \
    rm -f /tmp/ibgateway.sh

COPY autostart /defaults/autostart
COPY update-autostart /custom-cont-init.d/01-ibgateway-autostart
RUN chmod +x /defaults/autostart /custom-cont-init.d/01-ibgateway-autostart

EXPOSE 3000 3001 4001 4002
