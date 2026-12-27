# Dr's personal patches for WebRTC-Gateway

Base: upstream `main` @ `47507f07f2e69ee54ef253aac142e045e75d87a6` (v5.1.0).
This repository is a fork of `BeingNoAbility/WebRTC-Gateway`; `origin` is the personal fork and `upstream` keeps tracking the original repository.

## Local changes (fork main)

- **Portal / web**
  - Open `appFrame` `allow` list to all Permissions-Policy features recognized by Chrome (including `microphone`, `camera`, `geolocation`, `clipboard-read`, `display-capture`, `usb`, `serial`, `autoplay`, etc.).
  - Hide the Tier 2 (same-site / fixed-sandbox) top banner without changing actual isolation.
  - Hide the bottom-right floating HUD for non-owner visitors (capability/public); owner keeps it for share/settings/reset controls.
  - Share-link form: full TTL choices (15m/1h/24h/7d/30d/90d/365d/never), default **never expires**, default read/write, path `/`, max concurrent connections default **50** (blank or 0 = unlimited). List shows "Never expires" for `exp=0`.
  - Tailscale owner auto-login: on an ordinary node, fetch same-origin `/gw-tailnet-owner/<node>` (only reachable from Tailscale source IPs via nginx); feed the returned owner secret into the normal SPAKE2+ owner login. On 403 show a "Tailscale Network Required" page and do not show the password modal (public ordinary-node access is denied; `cap=` guest links still work).
- **Agent (Go)**
  - `CapabilityPayload.Exp == 0` means never expires (mint/verify/store prune/list updated); cap request accepts `no_expiry`; CLI `-mint-link never|forever` writes `Exp=0`.
  - `owner_tailnet_only` config (YAML / `-owner-tailnet-only` / `OWNER_TAILNET_ONLY`), **default true**: owner/password (SPAKE2+) auth is only advertised/allowed for Tailscale source IPs (`100.64.0.0/10`, `fd7a:115c:a1e0::/48`); capability links remain available from any network. Explicit `false` is supported via the `*bool` YAML field.
- These patches are deployed on Dewfor (signal) + Pi 0W (agent armv6); operational notes and the agent skill live in the separate personal repository `webrtc-gateway.agent`.

## Keeping up with upstream

This GitHub fork keeps the original repository as its fork parent. In a fresh clone the `upstream` remote may not exist yet; add it once:

```bash
git remote add upstream https://github.com/BeingNoAbility/WebRTC-Gateway.git
git fetch upstream
git merge upstream/main          # or: git rebase upstream/main
# resolve conflicts (most likely in the files listed above), run tests/build, then:
git push origin main
```

If you work from the `webrtc-gateway.agent` task repo's `upstream/` submodule, add the same `upstream` remote inside the submodule (the code fork is the submodule's `origin`) before fetching/merging.

After updating the code fork, bump the submodule pointer in the `webrtc-gateway.agent` repository:

```bash
git -C upstream fetch origin
git -C upstream checkout main && git -C upstream pull --ff-only
git add upstream && git commit -m "Bump WebRTC-Gateway fork submodule"
```
