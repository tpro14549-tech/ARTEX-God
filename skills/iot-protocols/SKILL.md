---
name: iot-protocols
description: Use when encountering non-HTTP IoT/OT protocol ports or devices — CoAP, Modbus/ICS, BLE, Zigbee/802.15.4, UPnP/SSDP, mDNS/DNS-SD, AMQP, etc. Provides discovery, enumeration, authentication, and authorization checks; write/control actions default to read-only and require authorization.
---

# IoT / OT Protocol Testing Cheatsheet

Beyond HTTP, IoT/OT devices expose numerous non-HTTP protocols. This skill summarizes **authorized** discovery and assessment methods per protocol. MQTT is covered separately in `mqtt-iov`; satellite in `satcom-recon`.

---

## Boundaries & Prohibitions (Agent Must Read)

| Allowed | Prohibited |
|---|---|
| Discovery, resource/service enumeration, reads, auth/authz **checks** | **Writing registers/coils** or altering state on OT/ICS devices affecting physical processes |
| Passive sniffing, reading broadcast/discovery responses | DoS, firmware flashing, factory resets, or provisioning hijacks on production devices |
| Small-wordlist weak-credential probes | Mass brute force or overwhelming low-power devices |

> ⚠️ **ICS/OT physical safety red line**: **Write operations** in Modbus/BACnet/DNP3 can actuate valves, motors, or PLCs and endanger human safety. **Default to read-only (read coils/registers, discover).** Confirming "unauthenticated write allowed" is already a high/critical finding — **do not actually write**.

---

## Port Quick Reference

| Protocol | Port | Notes |
|---|---|---|
| CoAP | 5683/udp (5684 DTLS) | Constrained-device REST-like |
| Modbus | 502/tcp | ICS, most common |
| BACnet | 47808/udp | Building automation |
| DNP3 | 20000/tcp | Power / water utilities |
| UPnP/SSDP | 1900/udp | Discovery; amplification surface |
| mDNS/DNS-SD | 5353/udp | LAN service discovery |
| AMQP | 5672/tcp (RabbitMQ UI 15672) | Message queue |
| BLE | — | Requires Bluetooth adapter |
| Zigbee/802.15.4 | — | Requires KillerBee hardware |

Baseline scan:

```bash
nmap -sU -sV -p 5683,1900,5353,47808 <HOST>
nmap -sV -p 502,20000,5672,15672 <HOST>
```

---

## CoAP (5683/udp)

```bash
coap-client -m get coap://<HOST>/.well-known/core      # Resource discovery (primary entry)
nmap -sU -p 5683 --script coap-resources <HOST>
```

- Enumerate resources listed under `/.well-known/core` and GET each.
- Check whether DTLS (`5684`) is enforced and whether unauthenticated requests succeed. Treat PUT/POST/DELETE as **permission checks only** without modifying device state.

## Modbus (502/tcp, ICS — Read-Only)

```bash
nmap -p 502 --script modbus-discover <HOST>            # Enumerate unit ID / device info
# mbtget / pymodbus read-only: coils and registers
mbtget -r3 -a 0 -n 10 <HOST>                           # Read holding registers
```

- Modbus has no built-in authentication — reachability alone often grants read access.
- **Never send write function codes** (`05/06/0F/10`) to production equipment; verify writability only on an authorized, isolated test PLC.

## BLE (Bluetooth Adapter Required)

```bash
bluetoothctl scan on                                   # Discover devices
gatttool -b <MAC> --primary                            # Enumerate GATT services
gatttool -b <MAC> --characteristics                    # Enumerate characteristics
gatttool -b <MAC> --char-read -a <handle>              # Read characteristic value
```

- Focus on Just-Works pairing (no MITM protection), plaintext sensitive reads/writes, and replayability.
- Advanced: `bettercap` (BLE module), `nRF Connect`, `btlejack` (authorized testing only).

## Zigbee / 802.15.4 (KillerBee Hardware Required)

```bash
zbstumbler                                             # Scan channels/networks
zbdump -f 15 -w capture.pcap                           # Capture target channel
```

- Check default/leaked Trust Center Link Keys (e.g. `ZigBeeAlliance09`), plaintext joining, and replayable switch/lock frames (authorized test gear only).

## UPnP / SSDP (1900/udp)

```bash
nmap -sU -p 1900 --script upnp-info <HOST>
upnpc -l                                               # List IGD port-mapping capabilities
```

- Check unauthenticated port mapping (internal exposure), XML device descriptions leaking model/serial, and SSDP reflection amplification.

## mDNS / DNS-SD (5353/udp)

```bash
avahi-browse -a -t                                     # Enumerate LAN advertised services
nmap -sU -p 5353 --script dns-service-discovery <HOST>
```

- Quickly map LAN devices and services (printers, NAS, cameras, smart home, Chromecast) with hostnames and ports.

## AMQP (5672 / RabbitMQ UI 15672)

```bash
nmap -p 5672 --script amqp-info <HOST>
# RabbitMQ default guest/guest (older versions permit remote login)
curl -s -u guest:guest http://<HOST>:15672/api/overview | head
```

---

## Companion: Firmware & Hardware

- Extract and inspect firmware (`binwalk -eM firmware.bin`, `firmware-mod-kit`) for hardcoded credentials, certs, private keys, backdoors, update URLs, and broker/API endpoints.
- Hardware debug ports (UART/JTAG/SPI Flash) require physical access and fall under hardware testing.
- Feed extracted broker URLs/certs/topics back into `mqtt-iov` and APIs back into `api-recon`.

---

## Deliverables

- Call `report_finding` for each confirmed issue: unauthenticated access, default/leaked keys, plaintext transport, unauthorized OT write capability, unauthorized UPnP port mapping, default admin creds, hardcoded firmware secrets.
- Call `insert_assets` for discovered services/devices (protocol, port, model, firmware version).
- For OT/physical findings, **explicitly note that no write operation was performed (permission check only)** and recommend authentication, network segmentation, and removing defaults.
