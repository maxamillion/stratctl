#!/bin/bash
set -e

# LNCO Network Prototype Script
# This script demonstrates the commands the LNCO Agent would execute to set up the mesh.

# Mock Configuration
NODE_IP="10.100.0.1"
NODE_SUBNET="10.244.1.0/24"
PEER_IP="10.100.0.2"
PEER_PUBKEY="<PEER_PUBLIC_KEY>"
PEER_ENDPOINT="192.168.1.20:51820"
PEER_SUBNET="10.244.2.0/24"

echo ">>> LNCO Network Agent Prototype <<<"
echo "Initializing Node Networking..."

# 1. Check Dependencies
if ! command -v wg &> /dev/null; then
    echo "Warning: 'wg' (WireGuard) not found. Proceeding in simulation mode."
    # Mocking wg for the script
    wg() {
        if [ "$1" == "genkey" ]; then
            echo "MOCK_PRIVATE_KEY_$(date +%s)"
        elif [ "$1" == "pubkey" ]; then
            echo "MOCK_PUBLIC_KEY_$(date +%s)"
        fi
    }
fi

if ! command -v ip &> /dev/null; then
    echo "Warning: 'ip' command not found. Proceeding in simulation mode."
fi

echo "[*] Generating Keys..."
# In a real agent, we'd save these to /etc/lnco/
PRIVKEY=$(wg genkey)
PUBKEY=$(echo "$PRIVKEY" | wg pubkey)
echo "    Node Public Key: $PUBKEY"

echo "[*] Configuring WireGuard Interface (wg0)..."
# Create the interface
echo "    CMD: ip link add dev wg0 type wireguard"
echo "    CMD: ip address add dev wg0 $NODE_IP/24"
echo "    CMD: wg set wg0 listen-port 51820 private-key <(echo $PRIVKEY)"
echo "    CMD: ip link set up dev wg0"

# 2. Add Peer (Simulated)
echo "[*] Adding Peer Node (Node 2)..."
echo "    CMD: wg set wg0 peer $PEER_PUBKEY allowed-ips $PEER_IP/32,$PEER_SUBNET endpoint $PEER_ENDPOINT"

# 3. Add Routes
echo "[*] Configuring Routing Table..."
# Traffic to the peer's Pod subnet (10.244.2.0/24) goes through the peer's WireGuard IP (10.100.0.2)
# WireGuard handles this via 'allowed-ips', but explicit routes usually needed in main table
# or we rely on wg-quick's routing magic. LNCO prefers explicit control.
echo "    CMD: ip route add $PEER_SUBNET dev wg0 scope link"

# 4. IPVS Setup (Simulated Service)
# Service IP: 10.96.0.10 (my-service) -> Backends: 10.244.2.5 (on Node 2)
SERVICE_IP="10.96.0.10"
BACKEND_IP="10.244.2.5"

if command -v ipvsadm &> /dev/null; then
    echo "[*] Configuring IPVS Load Balancer..."
    echo "    CMD: ipvsadm -A -t $SERVICE_IP:80 -s rr"
    echo "    CMD: ipvsadm -a -t $SERVICE_IP:80 -r $BACKEND_IP:80 -m"
else
    echo "[!] 'ipvsadm' not found, skipping IPVS demo commands."
fi

echo ">>> Setup Complete (Simulation) <<<"
