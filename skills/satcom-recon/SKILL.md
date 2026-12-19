---
name: satcom-recon
description: Use when assessing satellite communication (SATCOM) targets — IP-reachable management planes of VSAT/satellite modems and ground stations (Web/SNMP/SSH), plus passive SDR downlink capture and demodulation (Iridium/Inmarsat/VSAT/AIS/ADS-B/ACARS, etc.). Passive receive + management-plane testing only; no transmission.
---

# Satellite Communications (SATCOM) Recon & Testing

SATCOM assessments follow two complementary paths: **1) IP-reachable ground equipment management planes** (closest to standard pentesting, highest value) and **2) passive RF downlink capture and demodulation** (requires SDR hardware, focused on exposure/intel). Both assume **explicit authorization**.

---

## Boundaries & Prohibitions (Agent Must Read)

| Area | Allowed | Prohibited |
|---|---|---|
| **RF** | **Passive receive / IQ recording / downlink demodulation** (within permitted bands and authorized scope) | **Transmitting any signal to satellites/uplinks**; jamming or replaying uplinks |
| **GNSS** | Analyzing and detecting spoofing/jamming impact | Actually transmitting GPS/GNSS spoofing signals (illegal in most jurisdictions; endangers aviation/maritime safety) |
| **Content** | Analyzing signaling, exposure surface, plaintext configs | Decrypting or leaking private third-party communications; violating local privacy/wiretap laws |
| **Mgmt Plane** | Standard pentesting of authorized VSAT/modem management interfaces | Testing unauthorized operator or third-party terminals |

> ⚠️ **Legal red line**: Transmitting on satellite bands generally requires a license. Unauthorized transmission (including GNSS spoofing or uplink jamming/replay) is illegal in most countries and can endanger real aviation/maritime/emergency systems. This skill **defaults to receive-only, analysis-only, and management-plane testing**. Any TX/spoofing/replay requires explicit written authorization in a shielded, controlled environment.

---

## Path A: Ground Equipment Management Plane (Priority)

VSAT/satellite modems and ground stations (iDirect, Hughes HN/HT, Gilat, Comtech, Newtec, BGAN/Inmarsat terminals, etc.) typically expose an **IP-reachable management plane**, assessed like standard network/Web targets:

```bash
# Identify device and management services (Web/SNMP/Telnet/SSH/proprietary ports)
nmap -sV -p 22,23,80,161,443,8080 <MODEM_IP>
# Common SNMP public/private strings may reveal model, firmware, and config
snmpwalk -v2c -c public <MODEM_IP> system 2>/dev/null | head
```

Focus areas:
- **Default/weak credentials** (`admin/admin`, `admin/iDirect`, `installer`, etc.), unauthenticated status pages, and known CVEs for the firmware version.
- Use the **api-recon** skill on management Web UIs, then test standard Web issues (auth bypass, command injection, config download).
- Config backups often contain satellite parameters, routes, SNMP communities, and next-hop internal subnets — high-value info disclosure.
- Many terminals expose management interfaces directly on the public internet (identifiable via favicon/banner fingerprints).

> VSAT/BGAN **link plans and RF parameters** (frequency, symbol rate, modulation) are often readable from the management plane, guiding Path B passive reception without blind sweeping.

---

## Path B: Passive SDR Capture & Demodulation (Hardware Required)

Hardware: RTL-SDR (L-band for Iridium/Inmarsat/AIS/ADS-B with suitable LNA/antenna), HackRF/USRP (wider bandwidth), appropriate antennas and LNAs. Most software installs via `apt`/`pip` on Kali/Linux.

### B1 — Spectrum & Recording

```bash
rtl_sdr -f 1626000000 -s 2048000 -g 40 iridium.iq      # Record IQ (example: L-band near Iridium)
# Or use gqrx / SDR++ to visualize frequencies and inspectrum to inspect bursts/constellations
```

### B2 — Protocol Demodulation (Downlink/Broadcast, Passive)

| System | Band / Carrier | Common Tools | Observable Output |
|---|---|---|---|
| **Iridium** | 1616–1626 MHz | `gr-iridium` + `iridium-toolkit` | Frames/signaling, some plaintext paging messages (exposure analysis) |
| **Inmarsat STD-C / AERO** | L-band ~1.5 GHz | `scytale-C`, `JAERO` | EGC SafetyNET/maritime broadcasts, aviation ACARS-over-satellite |
| **VSAT (DVB-S/S2 downlink)** | Ku/C-band (dish + DVB card) | `TSDuck`, GSExtract-style tools | Encapsulated IP streams may be plaintext — classic satellite link leak |
| **AIS (Maritime)** | 161.975/162.025 MHz (incl. sat-AIS) | `AIS-catcher`, `rtl-ais` | Vessel position/identity (exposure/tracking analysis) |
| **ADS-B (Aviation)** | 1090 MHz | `dump1090` | Aircraft position/identity |
| **ACARS** | VHF 131 MHz / satellite | `acarsdec`, `JAERO` | Aviation text messages |
| **Weather Satellites** | 137 MHz (APT) / L-band (HRPT) | `SatDump` | Imagery (harmless target to verify your receive chain) |

Workflow: verify antenna/gain/sampling chain by pulling a NOAA/METEOR weather image with SatDump first, then decode the target system. Use decoded signaling/plaintext strictly for **exposure and leakage assessment**, not decrypting private content.

### B3 — GNSS (Analysis/Detection Only)

- Assess GPS/GNSS **spoofing and jamming resilience** (anti-spoof support, blind trust in NMEA).
- **Do not transmit** spoofing signals. If authorized testing genuinely requires resilience checks, use a licensed simulator inside a shielded chamber run by RF specialists.

---

## Deliverables

- Report management-plane issues (default creds, unauth pages, CVEs, config leaks) individually via `report_finding` and record modem/station IPs, services, and management endpoints via `insert_assets`.
- RF output: list of received systems, demodulatable signaling types, presence of plaintext IP/sensitive broadcasts, reception conditions, and limitations. Retain raw IQ/decoded artifacts strictly as evidence without leaking private third-party traffic.
- Clearly distinguish "IP-reachable management-plane vulnerabilities" (fixable standard defects) from "RF exposure" (usually design/link-layer encryption gaps).
