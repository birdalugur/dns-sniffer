# DNS Sniffer

This project is a **simple Go-based DNS sniffer** that listens to DNS traffic on the network and shows **which device (IP address) queries which domain name**.

Example output:

```text
[DNS] 10.100.17.72 → www.youtube.com (142.250.186.206, 2a00:1450:4007:80d::200e)
[DNS] 10.100.5.45 → www.youtube.com (142.250.186.206)
```

---

## Requirements

### System Dependencies

For **Linux**:

```bash
sudo apt update
sudo apt install -y libpcap-dev
```

> `libpcap-dev` is **required**. Without it, `pcap` build or runtime errors will occur.

---

## Installation and Usage

Clone the repository:

```bash
git clone https://github.com/birdalugur/dns-sniffer.git
cd dns-sniffer
```

Download Go dependencies:

```bash
go mod tidy
```

Build the binary:

```bash
go build -o dns-sniff
```

### Run as root

```bash
sudo ./dns-sniff
```

### Run without root

```bash
sudo setcap cap_net_raw,cap_net_admin=eip dns-sniff
./dns-sniff
```

Verify capabilities:

```bash
getcap dns-sniff
```

---

## Interface Selection

By default, the following interface is used in the code:

```go
iface := "eno1"
```

To list network interfaces on your system:

```bash
ip addr
```

---

## How It Works

* Listens on UDP port **53**
* Extracts domain names from the DNS **Question** section
* Extracts IP addresses (A / AAAA records) from the DNS **Answer** section
* The same domain may be queried by both the client and a proxy / DNS forwarder

---

## 📄 License

MIT License
