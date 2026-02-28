# How to Install Koun as PWA on Android

## Requirements

- Koun server running and accessible from your phone (same network)
- Chrome or Edge on Android

## Step 1: Make Server Accessible

Your server must be reachable from your phone. Options:

**A. Same WiFi network** — Find your PC's local IP:

```bash
ip addr show | grep "inet " | grep -v 127.0.0.1
# Example: 192.168.1.100
```

Then open `http://192.168.1.100:8080` on your phone.

**B. Reverse proxy with HTTPS** — Use Caddy or nginx with a domain for proper HTTPS (recommended for install prompt).

> **Note:** Chrome may not show the install prompt on plain HTTP. If so, use option B or the manual method below.

## Step 2: Install as PWA

### Automatic (if install banner appears)

1. Open Koun URL in Chrome
2. Login to the app
3. Chrome shows "Add to Home screen" banner at the bottom
4. Tap **Install**

### Manual (always works)

1. Open Koun URL in Chrome
2. Tap the **⋮** menu (top-right)
3. Tap **"Add to Home screen"** or **"Install app"**
4. Tap **Add**

## Result

- Koun appears on your home screen with the indigo icon
- Opens in standalone mode (no browser bar)
- Feels like a native app

## Troubleshooting

| Issue | Fix |
|-------|-----|
| No install prompt | Use manual method via ⋮ menu |
| "Site can't be reached" | Check server IP and firewall, ensure port 8080 is open |
| Service worker not registering | Must be HTTPS or localhost — use Caddy reverse proxy |
| App not updating | Hard refresh: pull down → tap reload, or clear app cache |
