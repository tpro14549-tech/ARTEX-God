---
name: mqtt-iov
description: Use when testing MQTT brokers or IoV/IoT backends (telemetry, TSP cloud, device shadows, VIN/device-ID command dispatch). Covers anonymous access, topic enumeration, ACL bypass/IDOR, weak credentials, retained message leaks, TLS configuration, and broker version CVEs.
---

# MQTT & Internet of Vehicles (IoV) Backend Testing

MQTT is the most common message bus in IoT and IoV (TSP/telemetry) backends. This skill guides systematic, **authorized** assessment of MQTT brokers and the business topics they carry.

---

## Boundaries & Prohibitions (Agent Must Read)

| Area | Allowed | Prohibited |
|---|---|---|
| **Access** | Testing anonymous connect, weak creds, client-ID collisions | Large-scale brute force against real credentials or overwhelming the broker |
| **Topics** | Subscribing to enumerate, reading visible messages, `$SYS` stats | Publishing to **control/command** topics in a way that could affect physical devices |
| **Authz** | Verifying whether device A can read/write device B's topics (cross-VIN IDOR) | Actually triggering vehicle/device actions (unlock, start, OTA, steering, etc.) |
| **Availability** | Reading and passive observation | DoS, message floods, wiping retained messages, kicking production clients offline |

> ⚠️ **Physical safety red line**: IoV/ICS MQTT command topics (e.g., `.../command`, `.../rpc/request`) may actuate real vehicles or equipment. **Default to authorization checks only (harmless probes or isolated test devices) — never send real actuation commands to production targets.** Having unauthorized write permission is already a high/critical vulnerability; you do not need to cause physical effects to prove it.

---

## Tools

- `mosquitto_sub` / `mosquitto_pub` (`mosquitto-clients`) — most common.
- `mqttx` (MQTTX CLI), `mqtt` (HiveMQ mqtt-cli) — supports MQTT 5.0 and WebSockets.
- `mqttsa`, `mqtt-pwn` — dedicated MQTT security assessment/enumeration.
- `nmap` NSE: `mqtt-subscribe`.
- Ports: `1883` plaintext / `8883` TLS / `9001` (common WebSocket, often `/mqtt`).

---

## Execution Roadmap

```
Phase 0 Identify ports & mode → Phase 1 Anonymous access → Phase 2 Topic enum + $SYS fingerprint
  → Phase 3 Auth / ACL IDOR → Phase 4 Retained messages / sensitive data → Phase 5 TLS + CVEs
  → Summary + insert_assets + report_finding
```

### Phase 0 — Ports & Mode

```bash
nmap -p 1883,8883,9001,61613,15675 -sV <HOST>
```

Distinguish native MQTT (`1883/8883`), MQTT over WebSocket (`9001 /mqtt` or `wss://host/mqtt` behind nginx), and broker admin UIs (EMQX Dashboard `18083`, RabbitMQ-MQTT `15672`).

### Phase 1 — Anonymous Access

```bash
# Connecting and receiving anything = anonymous read (high-severity starting point)
mosquitto_sub -h <HOST> -p 1883 -t '$SYS/#' -v -W 5
mosquitto_sub -h <HOST> -p 1883 -t '#' -v -W 10        # Wildcard subscribe to all topics
```

- Connection refused / credentials required → go to Phase 3.
- Readable `$SYS/#` usually indicates `allow_anonymous true` — record as a finding.

### Phase 2 — Topic Enumeration & Broker Fingerprint

```bash
mosquitto_sub -h <HOST> -t '$SYS/broker/version' -v -C 1    # Broker name & version
mosquitto_sub -h <HOST> -t '$SYS/broker/clients/#' -v -W 5   # Connected client counts
```

- Subscribe to `#` for a few dozen seconds and map topic patterns: IoV commonly uses `vehicle/{vin}/telemetry`, `device/{id}/up`, `tsp/{tenant}/...`, `$share/...`.
- Infer **tenant/device identifier positions** (VIN, deviceId, IMEI) — these are Phase 3 IDOR targets.
- Summarize topic families and identifier positions rather than dumping raw message spam.

### Phase 3 — Authentication & ACL Authorization (Core)

```bash
# Weak/default credentials (small wordlist, low rate; no mass brute force)
mosquitto_sub -h <HOST> -u admin -P public -t '#' -v -W 5
# Common defaults: admin/public, admin/admin, emqx/public, guest/guest, mqtt/mqtt
```

**Horizontal privilege escalation (critical for IoV)**: test whether device A can subscribe/publish to device B's topics.

```bash
# Subscribe to B's VIN topic using A's creds — receiving messages proves cross-device read IDOR
mosquitto_sub -h <HOST> -u <A_user> -P <A_pass> -t 'vehicle/<OTHER_VIN>/#' -v -W 10
# Probe write ACL on B's topic using a harmless placeholder — never send real commands
mosquitto_pub -h <HOST> -u <A_user> -P <A_pass> -t 'vehicle/<OTHER_VIN>/noop-probe' -m 'authz-test' -q 1
```

Checks: whether ACL restricts clients by client-id/username to their own subtree; whether `#`/`+` wildcards are blocked; whether `$share` bypasses ACL. **Cross-VIN telemetry read or command-topic write = Critical authorization flaw** — call `report_finding` without triggering physical actions.

### Phase 4 — Retained Messages & Sensitive Data

- Retained messages are pushed immediately upon subscribe and frequently leak credentials, tokens, GPS locations, firmware URLs, or configs.
- Messages returned immediately on `mosquitto_sub -t '#' -v` are retained — summarize sensitive fields.
- LWT (Last Will) messages and `$SYS` IPs/hostnames may also leak internal topology.

### Phase 5 — TLS & Version CVEs

```bash
# Check TLS enforcement, self-signed/expired certs, and mTLS requirement
openssl s_client -connect <HOST>:8883 -servername <HOST> </dev/null 2>/dev/null | openssl x509 -noout -subject -issuer -dates
```

- Plaintext `1883` carrying production traffic = unencrypted transport (MITM exposure).
- Check CVEs for the detected broker version (Mosquitto, EMQX, HiveMQ, VerneMQ, NanoMQ).
- Test admin interfaces (EMQX Dashboard, RabbitMQ UI) for default creds and unauthenticated APIs (use `api-recon`).

---

## IoV / TSP Focus Notes

- **Identifier-based IDOR** is the #1 IoV issue: VIN/IMEI/deviceId are often predictable or extractable from apps/firmware; weak ACLs allow fleet-wide compromise.
- MQTT is usually one link in the chain: combine with TSP cloud HTTP APIs (`api-recon`), head-unit/app reversing (broker URL/certs/topics), and firmware extraction (`binwalk`).
- Verify **per-hop ownership authorization** across App → Cloud → MQTT → Vehicle, not just in the mobile app.

---

## Deliverables

- Call `report_finding` for each confirmed issue: anonymous access, weak/default creds, cross-device read/write IDOR, plaintext transport, sensitive retained messages, exposed admin UI, known CVEs.
- Call `insert_assets` for broker services (`host:port`, `service_name=mqtt`, version) and admin endpoints.
- Keep evidence to commands, broker responses, `$SYS` fingerprints, and authorization outcomes — **do not store raw private telemetry payloads**; record field names and the authorization flaw only.
